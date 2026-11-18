// Package api — HTTP API spider-go: чтение данных, управление парсингом, метрики.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Server — HTTP-сервер API.
type Server struct {
	http   *http.Server
	logger *slog.Logger
}

// NewServer создаёт сервер на addr.
func NewServer(addr string, handler http.Handler, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		http: &http.Server{
			Addr:              addr,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
		},
		logger: logger,
	}
}

// Start запускает сервер в отдельной горутине. Возвращает канал завершения.
func (s *Server) Start() <-chan error {
	errCh := make(chan error, 1)
	go func() {
		s.logger.Info("api server starting", "addr", s.http.Addr)
		if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()
	return errCh
}

// Shutdown gracefully останавливает сервер.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
