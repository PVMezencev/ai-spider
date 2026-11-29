package python

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// ErrOutputLimit — превышен лимит размера вывода.
var ErrOutputLimit = errors.New("python: output limit exceeded")

// CallTimeout — по умолчанию таймаут вызова.
const CallTimeout = 30 * time.Second

// CallFuncOptions — настройки вызова функции.
type CallFuncOptions struct {
	Timeout time.Duration // по умолчанию CallTimeout
}

// CallFunc вызывает функцию Python-модуля через пул (rpc_server.py).
// name — "mod.func", args — именованные аргументы.
func (p *Pool) CallFunc(ctx context.Context, name string, args map[string]any) (any, error) {
	return p.CallFuncOpts(ctx, name, args, CallFuncOptions{})
}

// CallFuncOpts — то же, что CallFunc, но с настройками.
func (p *Pool) CallFuncOpts(ctx context.Context, name string, args map[string]any, opts CallFuncOptions) (any, error) {
	if p == nil {
		return nil, errors.New("python: pool is nil")
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = CallTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	proc, err := p.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	resp, callErr := proc.Call(ctx, Request{Call: name, Args: args})
	// Если таймаут сработал — процесс мог зависнуть: убиваем и рестартуем.
	if ctx.Err() == context.DeadlineExceeded {
		p.KillAndRestart(ctx, proc)
		return nil, fmt.Errorf("python: %s: %w", name, context.DeadlineExceeded)
	}
	p.Release(proc)
	if callErr != nil {
		return nil, callErr
	}
	if resp.IsError() {
		return nil, fmt.Errorf("python: %s: %s", name, resp.Error)
	}
	return resp.Result, nil
}

// RunScriptOptions — настройки запуска отдельного скрипта.
type RunScriptOptions struct {
	PythonPath string // по умолчанию "python3"
	Timeout    time.Duration
	MaxOutput  int64 // лимит stdout в байтах, по умолчанию 10 МБ
	Env        []string
}

// RunScript запускает отдельный Python-скрипт (не из пула):
// python script.py --json-args '<json>'. Ожидает на stdout JSON
// вида {"result": ...} (допустим и произвольный JSON-объект).
func (p *Pool) RunScript(ctx context.Context, script string, args []string, opts RunScriptOptions) (map[string]any, error) {
	py := opts.PythonPath
	if py == "" {
		py = "python3"
	}
	if opts.Timeout <= 0 {
		opts.Timeout = CallTimeout
	}
	if opts.MaxOutput <= 0 {
		opts.MaxOutput = 10 * 1024 * 1024
	}

	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	fullArgs := append([]string{script}, args...)
	cmd := exec.CommandContext(ctx, py, fullArgs...)
	if len(opts.Env) > 0 {
		cmd.Env = append(cmd.Environ(), opts.Env...)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	lw := &limitedWriter{w: &stdout, limit: opts.MaxOutput}
	cmd.Stdout = lw
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("python: script %s timeout after %s: %w", script, opts.Timeout, context.DeadlineExceeded)
	}
	if lw.limited {
		return nil, fmt.Errorf("python: script %s: %w (limit %d bytes)", script, ErrOutputLimit, opts.MaxOutput)
	}
	if runErr != nil {
		return nil, fmt.Errorf("python: run %s: %w: stderr: %s", script, runErr, truncate(stderr.String(), 2048))
	}

	var out map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return nil, fmt.Errorf("python: script %s: stdout is not JSON: %w: %s", script, err, truncate(stdout.String(), 256))
	}
	return out, nil
}

// limitedWriter — writer, который фиксирует превышение лимита.
type limitedWriter struct {
	w       *bytes.Buffer
	limit   int64
	written int64
	limited bool
}

func (l *limitedWriter) Write(b []byte) (int, error) {
	if l.written+int64(len(b)) > l.limit {
		l.limited = true
		return 0, ErrOutputLimit
	}
	n, err := l.w.Write(b)
	l.written += int64(n)
	return n, err
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
