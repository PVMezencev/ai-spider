package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "spider.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadValid(t *testing.T) {
	path := writeTempConfig(t, `
api:
  addr: ":9090"
  log_level: debug
http:
  timeout_sec: 15
  retries: 2
  user_agents:
    - "Mozilla/5.0"
sources:
  - name: echo
    schedule: "0 4 * * *"
    rps: 2
    max_pages: 10
    raw_snapshot: true
storage:
  postgres_dsn: "postgres://localhost/spider"
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.API.Addr != ":9090" || cfg.HTTP.TimeoutSec != 15 || cfg.HTTP.Retries != 2 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if len(cfg.Sources) != 1 || cfg.Sources[0].Name != "echo" || cfg.Sources[0].RPS != 2 {
		t.Fatalf("unexpected sources: %+v", cfg.Sources)
	}
	if !cfg.Sources[0].RawSnapshot {
		t.Fatal("raw_snapshot lost")
	}
}

func TestLoadDefaults(t *testing.T) {
	path := writeTempConfig(t, `
sources:
  - name: echo
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.API.Addr != ":8080" {
		t.Fatalf("default addr: %q", cfg.API.Addr)
	}
	if cfg.HTTP.TimeoutSec != 30 || cfg.HTTP.Retries != 3 {
		t.Fatalf("defaults not applied: %+v", cfg.HTTP)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	path := writeTempConfig(t, `sources: [unclosed`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load("/nonexistent/spider.yaml"); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestValidateDuplicateSource(t *testing.T) {
	path := writeTempConfig(t, `
sources:
  - name: echo
  - name: echo
`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for duplicate source")
	}
}

func TestValidateEmptySourceName(t *testing.T) {
	path := writeTempConfig(t, `
sources:
  - name: ""
`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for empty source name")
	}
}

func TestEnvOverrides(t *testing.T) {
	path := writeTempConfig(t, `
storage:
  postgres_dsn: "from-file"
`)
	t.Setenv("SPIDER_PG_DSN", "from-env")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Storage.PostgresDSN != "from-env" {
		t.Fatalf("env override not applied: %q", cfg.Storage.PostgresDSN)
	}
}
