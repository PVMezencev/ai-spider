package python

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// PoolOptions — настройки пула процессов.
type PoolOptions struct {
	Size      int // размер пула, по умолчанию 2
	Process   ProcessOptions
	Logger    *slog.Logger
	AutoStart bool // автоматически стартовать процессы при создании
}

// Pool — пул Python-процессов с очередью свободных.
type Pool struct {
	opts   PoolOptions
	mu     sync.Mutex
	procs  []*Process
	free   chan *Process
	closed atomic.Bool
	replMu sync.Mutex // сериализует replaceDead
	logger *slog.Logger
}

// NewPool создаёт пул и (если AutoStart) стартует Size процессов.
func NewPool(ctx context.Context, opts PoolOptions) (*Pool, error) {
	if opts.Size <= 0 {
		opts.Size = 2
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	p := &Pool{
		opts:   opts,
		free:   make(chan *Process, opts.Size),
		logger: opts.Logger,
	}
	if opts.AutoStart {
		for i := 0; i < opts.Size; i++ {
			proc, err := StartProcess(ctx, opts.Process, opts.Logger)
			if err != nil {
				p.Close()
				return nil, fmt.Errorf("python: pool start process %d: %w", i, err)
			}
			p.mu.Lock()
			p.procs = append(p.procs, proc)
			p.mu.Unlock()
			p.free <- proc
		}
	}
	return p, nil
}

// Acquire забирает свободный процесс из пула.
// Если все заняты — ждёт освобождения (до ctx.Done()).
func (p *Pool) Acquire(ctx context.Context) (*Process, error) {
	if p.closed.Load() {
		return nil, fmt.Errorf("python: pool is closed")
	}
	select {
	case proc := <-p.free:
		if !proc.Alive() {
			// Процесс умер — рестартуем.
			return p.replaceDead(ctx, proc)
		}
		return proc, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Release возвращает процесс в пул.
func (p *Pool) Release(proc *Process) {
	if p.closed.Load() {
		return
	}
	if !proc.Alive() {
		// Упавший процесс заменяем новым.
		go p.replaceDead(context.Background(), proc)
		return
	}
	select {
	case p.free <- proc:
	default:
		// Пул переполнен (не должно быть) — убиваем лишний.
		proc.Terminate()
		go p.replaceDead(context.Background(), proc)
	}
}

// KillAndRestart убивает процесс и запускает замену (синхронно).
// Используется, когда процесс мог зависнуть (таймаут вызова).
func (p *Pool) KillAndRestart(ctx context.Context, proc *Process) {
	proc.Terminate()
	if p.closed.Load() {
		return
	}
	if !proc.Alive() {
		go p.replaceDead(context.Background(), proc)
		return
	}
	// Процесс ещё не отметился мёртвым — ждём детект смерти.
	deadline := time.Now().Add(2 * time.Second)
	for proc.Alive() && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	go p.replaceDead(context.Background(), proc)
}

// replaceDead заменяет мёртвый процесс новым и кладёт его в free.
// Сериализовано: не более одного рестарта одновременно.
func (p *Pool) replaceDead(ctx context.Context, dead *Process) (*Process, error) {
	p.replMu.Lock()
	defer p.replMu.Unlock()

	p.mu.Lock()
	for i, pr := range p.procs {
		if pr == dead {
			p.procs[i] = nil
		}
	}
	p.mu.Unlock()

	newProc, err := StartProcess(ctx, p.opts.Process, p.logger)
	if err != nil {
		p.logger.Error("python: pool restart failed", "error", err)
		return nil, err
	}
	p.mu.Lock()
	for i, pr := range p.procs {
		if pr == nil {
			p.procs[i] = newProc
			break
		}
	}
	p.mu.Unlock()
	// Если пул закрыт или процесс мёртвый — не кладём в free.
	if p.closed.Load() || !newProc.Alive() {
		return newProc, nil
	}
	select {
	case p.free <- newProc:
	default:
		newProc.Terminate()
	}
	return newProc, nil
}

// Size — размер пула.
func (p *Pool) Size() int { return p.opts.Size }

// FreeCount — сколько процессов сейчас свободно.
func (p *Pool) FreeCount() int { return len(p.free) }

// Close закрывает пул и завершает все процессы.
func (p *Pool) Close() error {
	if !p.closed.CompareAndSwap(false, true) {
		return nil
	}
	close(p.free)
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, proc := range p.procs {
		if proc != nil {
			proc.Terminate()
		}
	}
	return nil
}
