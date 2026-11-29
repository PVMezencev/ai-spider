package python

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"sync"
	"sync/atomic"
)

// ErrProcessDead — Python-процесс завершился.
var ErrProcessDead = errors.New("python: process is dead")

// ProcessOptions — настройки процесса.
type ProcessOptions struct {
	PythonPath string // по умолчанию "python3"
	Script     string // путь к скрипту (rpc_server.py)
	Env        []string
}

// stdoutLine — строка из stdout процесса.
type stdoutLine struct {
	data []byte
	err  error // io.EOF или ошибка чтения
}

// Process — один Python-процесс с JSON-RPC по stdin/stdout.
type Process struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	lines  chan stdoutLine
	logger *slog.Logger
	mu     sync.Mutex
	nextID atomic.Int64
	dead   atomic.Bool
}

// StartProcess запускает Python-процесс.
func StartProcess(ctx context.Context, opts ProcessOptions, logger *slog.Logger) (*Process, error) {
	if logger == nil {
		logger = slog.Default()
	}
	py := opts.PythonPath
	if py == "" {
		py = "python3"
	}
	cmd := exec.CommandContext(ctx, py, opts.Script)
	if len(opts.Env) > 0 {
		cmd.Env = append(cmd.Environ(), opts.Env...)
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("python: stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("python: stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("python: stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("python: start %s: %w", py, err)
	}

	p := &Process{
		cmd:    cmd,
		stdin:  stdin,
		lines:  make(chan stdoutLine, 64),
		logger: logger,
	}

	// Чтение stdout в отдельном goroutine — чтобы Call мог использовать select по ctx.
	go func() {
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024) // до 16 МБ на строку
		for scanner.Scan() {
			line := stdoutLine{data: append([]byte(nil), scanner.Bytes()...)}
			select {
			case p.lines <- line:
			default:
				// Буфер переполнен — пропускаем строку (не должно быть).
			}
		}
		err := scanner.Err()
		if err == nil {
			err = io.EOF
		}
		p.lines <- stdoutLine{err: err}
		close(p.lines)
	}()

	// Логирование stderr.
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			logger.Warn("python stderr", "line", scanner.Text())
		}
	}()

	// Детект смерти процесса.
	go func() {
		err := cmd.Wait()
		p.dead.Store(true)
		if err != nil && ctx.Err() == nil {
			logger.Warn("python process exited", "error", err)
		}
		// Закрываем stdin, чтобы писатель не завис на мёртвом процессе.
		_ = p.stdin.Close()
	}()

	return p, nil
}

// Call выполняет вызов функции и ждёт ответ с совпадающим id.
func (p *Process) Call(ctx context.Context, req Request) (Response, error) {
	if p.dead.Load() {
		return Response{}, ErrProcessDead
	}
	if req.ID == 0 {
		req.ID = int(p.nextID.Add(1))
	}
	data, err := req.Encode()
	if err != nil {
		return Response{}, err
	}

	p.mu.Lock()
	if _, err := p.stdin.Write(data); err != nil {
		p.mu.Unlock()
		p.dead.Store(true)
		return Response{}, fmt.Errorf("python: write: %w", err)
	}
	p.mu.Unlock()

	// Читаем строки из channel, пока не найдём ответ с нашим id.
	for {
		select {
		case <-ctx.Done():
			p.dead.Store(true)
			return Response{}, ctx.Err()
		case line, ok := <-p.lines:
			if !ok {
				// Channel закрыт — процесс мёртв.
				p.dead.Store(true)
				return Response{}, ErrProcessDead
			}
			if line.err != nil {
				p.dead.Store(true)
				return Response{}, fmt.Errorf("python: read: %w", line.err)
			}
			resp, err := DecodeResponse(line.data)
			if err != nil {
				continue // мусорная строка — пропускаем
			}
			if resp.ID != req.ID {
				continue // чужой ответ — пропускаем (не должно быть в одиночном процессе)
			}
			return resp, nil
		}
	}
}

// Ping проверяет живость процесса.
func (p *Process) Ping(ctx context.Context) error {
	resp, err := p.Call(ctx, Request{Ping: true})
	if err != nil {
		return err
	}
	if resp.IsError() {
		return fmt.Errorf("python: ping error: %s", resp.Error)
	}
	return nil
}

// Alive — жив ли процесс.
func (p *Process) Alive() bool { return !p.dead.Load() }

// Terminate завершает процесс.
func (p *Process) Terminate() error {
	if p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Kill()
}
