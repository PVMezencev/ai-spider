// Package config — загрузка конфигурации spider-go из YAML.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config — корневая конфигурация приложения.
type Config struct {
	API     APIConfig     `yaml:"api"`
	HTTP    HTTPConfig    `yaml:"http"`
	Sources []SourceConfig `yaml:"sources"`
	Storage StorageConfig `yaml:"storage"`
	Python  PythonConfig  `yaml:"python"`
	Browser BrowserConfig `yaml:"browser"`
}

// APIConfig — настройки HTTP API.
type APIConfig struct {
	Addr    string `yaml:"addr"`     // ":8080"
	APIKey  string `yaml:"api_key"`  // пустой = аутентификация выключена
	LogLevel string `yaml:"log_level"` // debug|info|warn|error
}

// HTTPConfig — настройки HTTP-клиента парсеров.
type HTTPConfig struct {
	TimeoutSec      int      `yaml:"timeout_sec"`       // таймаут запроса, по умолчанию 30
	Retries         int      `yaml:"retries"`           // число ретраев, по умолчанию 3
	RateLimitRPS    float64  `yaml:"rate_limit_rps"`    // общий лимит RPS, 0 = без лимита
	UserAgents      []string `yaml:"user_agents"`       // список UA для ротации
	ProxyListFile   string   `yaml:"proxy_list_file"`   // файл со списком прокси (http://user:pass@host:port)
}

// SourceConfig — настройки источника (ресурса).
type SourceConfig struct {
	Name         string         `yaml:"name"`          // имя, совпадает с Parser.Name()
	Schedule     string         `yaml:"schedule"`      // cron-выражение полного обхода
	RPS          float64        `yaml:"rps"`           // rate-limit на источник
	Burst        int            `yaml:"burst"`         // burst для token bucket
	MaxPages     int            `yaml:"max_pages"`     // лимит страниц за прогон
	MaxItems     int            `yaml:"max_items"`     // лимит элементов за прогон
	RawSnapshot  bool           `yaml:"raw_snapshot"`  // класть HTML в S3
	BlockQuarantineMin int      `yaml:"block_quarantine_min"` // карантин при блокировке, мин
	Options      map[string]any `yaml:"options"`       // параметры, передаваемые парсеру
}

// StorageConfig — настройки хранилищ.
type StorageConfig struct {
	PostgresDSN string `yaml:"postgres_dsn"` // или env SPIDER_PG_DSN
	ClickHouseDSN string `yaml:"clickhouse_dsn"` // или env SPIDER_CH_DSN
	S3Endpoint    string `yaml:"s3_endpoint"`  // или env SPIDER_S3_ENDPOINT
	S3Bucket      string `yaml:"s3_bucket"`
	S3Region      string `yaml:"s3_region"`
}

// PythonConfig — настройки Python-интеграции.
type PythonConfig struct {
	Enabled     bool   `yaml:"enabled"`
	PythonPath  string `yaml:"python_path"` // по умолчанию "python3"
	ScriptsDir  string `yaml:"scripts_dir"` // по умолчанию "python"
	PoolSize    int    `yaml:"pool_size"`   // по умолчанию 2
	CallTimeoutSec int  `yaml:"call_timeout_sec"` // по умолчанию 30
}

// BrowserConfig — настройки headless-браузеров.
type BrowserConfig struct {
	Enabled        bool   `yaml:"enabled"`
	ExecutablePath string `yaml:"executable_path"` // пустой = автопоиск playwright
	Pages          int    `yaml:"pages"`           // одновременных страниц, по умолчанию 2
	FetchTimeoutSec int   `yaml:"fetch_timeout_sec"` // по умолчанию 30
	UserAgent      string `yaml:"user_agent"`
}

// Load читает и валидирует конфигурацию из YAML-файла.
// Секреты (DSN) можно передавать через env: SPIDER_PG_DSN, SPIDER_CH_DSN,
// SPIDER_S3_ENDPOINT — env перекрывают значения из файла.
func Load(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("config: read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("config: parse %s: %w", path, err)
	}
	applyEnvOverrides(&cfg)
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("SPIDER_PG_DSN"); v != "" {
		cfg.Storage.PostgresDSN = v
	}
	if v := os.Getenv("SPIDER_CH_DSN"); v != "" {
		cfg.Storage.ClickHouseDSN = v
	}
	if v := os.Getenv("SPIDER_S3_ENDPOINT"); v != "" {
		cfg.Storage.S3Endpoint = v
	}
}

// applyDefaults заполняет значения по умолчанию.
func (c *Config) applyDefaults() {
	if c.API.Addr == "" {
		c.API.Addr = ":8080"
	}
	if c.HTTP.TimeoutSec <= 0 {
		c.HTTP.TimeoutSec = 30
	}
	if c.HTTP.Retries <= 0 {
		c.HTTP.Retries = 3
	}
	if c.Python.PoolSize <= 0 {
		c.Python.PoolSize = 2
	}
	if c.Browser.Pages <= 0 {
		c.Browser.Pages = 2
	}
}

// Validate проверяет конфигурацию на корректность.
func (c Config) Validate() error {
	seen := map[string]bool{}
	for _, s := range c.Sources {
		if s.Name == "" {
			return fmt.Errorf("config: source with empty name")
		}
		if seen[s.Name] {
			return fmt.Errorf("config: duplicate source %q", s.Name)
		}
		seen[s.Name] = true
	}
	return nil
}
