// Команда spider — главный бинарник: рантайм парсеров, планировщик, API.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"spider-go/internal/config"
	"spider-go/internal/core"

	_ "spider-go/parsers/echo"
)

func main() {
	configPath := flag.String("config", "configs/spider.yaml", "путь к YAML-конфигурации")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "spider: %v\n", err)
		os.Exit(1)
	}

	logger := newLogger(cfg.API.LogLevel)
	slog.SetDefault(logger)
	logger.Info("spider starting", "config", *configPath)

	// Парсеры регистрируются в init() пакетов parsers/*,
	// подключённых через blank-импорты ниже (по мере появления).
	parsers := core.All()
	logger.Info("parsers registered", "count", len(parsers), "names", names(parsers))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// TODO(T1.7): запуск планировщика и API.
	<-ctx.Done()
	logger.Info("spider stopped")
}

func newLogger(level string) *slog.Logger {
	var l slog.Level
	switch level {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}

func names(parsers []core.Parser) []string {
	out := make([]string, 0, len(parsers))
	for _, p := range parsers {
		out = append(out, p.Name())
	}
	return out
}
