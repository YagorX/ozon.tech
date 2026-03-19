package config

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

const (
	StorageMemory   = "memory"
	StoragePostgres = "postgres"

	defaultMemoryConfigPath   = "config/memory.yaml"
	defaultPostgresConfigPath = "config/postgres.yaml"
)

var (
	configPathFlag  = flag.String("config", "", "path to config file")
	storageTypeFlag = flag.String("storage", StorageMemory, "storage type: memory or postgres")
)

type Config struct {
	ServiceName     string        `yaml:"service_name" env:"SERVICE_NAME" env-default:"url-shortener"`
	Env             string        `yaml:"env" env:"APP_ENV" env-default:"local"`
	Version         string        `yaml:"version" env:"APP_VERSION" env-default:"dev"`
	LogLevel        string        `yaml:"log_level" env:"LOG_LEVEL" env-default:"info"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env:"SHUTDOWN_TIMEOUT" env-default:"10s"`

	StorageType string         `yaml:"-" env:"-"`
	HTTP        HTTPConfig     `yaml:"http"`
	Postgres    PostgresConfig `yaml:"postgres"`
	InMemory    InMemoryConfig `yaml:"inmemory"`
}

type HTTPConfig struct {
	Port         int           `yaml:"port" env:"HTTP_PORT" env-default:"8080"`
	BaseURL      string        `yaml:"base_url" env:"BASE_URL" env-default:"http://localhost:8080"`
	ReadTimeout  time.Duration `yaml:"read_timeout" env:"HTTP_READ_TIMEOUT" env-default:"5s"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"HTTP_WRITE_TIMEOUT" env-default:"10s"`
	IdleTimeout  time.Duration `yaml:"idle_timeout" env:"HTTP_IDLE_TIMEOUT" env-default:"30s"`
}

type PostgresConfig struct {
	DSN             string        `yaml:"dsn" env:"POSTGRES_DSN"`
	MaxOpenConns    int           `yaml:"max_open_conns" env:"POSTGRES_MAX_OPEN_CONNS" env-default:"10"`
	MaxIdleConns    int           `yaml:"max_idle_conns" env:"POSTGRES_MAX_IDLE_CONNS" env-default:"5"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env:"POSTGRES_CONN_MAX_LIFETIME" env-default:"30m"`
}

type InMemoryConfig struct {
	InitialCapacity int `yaml:"initial_capacity" env:"INMEMORY_INITIAL_CAPACITY" env-default:"1024"`
}

func Load() (*Config, error) {
	if !flag.Parsed() {
		flag.Parse()
	}

	storageType := resolveStorageType()
	path := resolveConfigPath(storageType)

	var cfg Config

	if path != "" {
		if err := readConfigFileIfExists(path, &cfg); err != nil {
			return nil, err
		}
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("read config from env: %w", err)
	}

	cfg.StorageType = storageType

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func LoadByPath(path string) (*Config, error) {
	if !flag.Parsed() {
		flag.Parse()
	}

	var cfg Config
	if err := readConfigFile(path, &cfg); err != nil {
		return nil, err
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("read config from env: %w", err)
	}

	cfg.StorageType = resolveStorageType()

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.ServiceName == "" {
		return fmt.Errorf("service_name is required")
	}
	if c.Env == "" {
		return fmt.Errorf("env is required")
	}
	if c.Version == "" {
		return fmt.Errorf("version is required")
	}
	if c.LogLevel == "" {
		return fmt.Errorf("log_level is required")
	}
	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("shutdown_timeout must be > 0")
	}

	if c.HTTP.Port <= 0 || c.HTTP.Port > 65535 {
		return fmt.Errorf("http.port must be in range 1..65535")
	}
	if c.HTTP.BaseURL == "" {
		return fmt.Errorf("http.base_url is required")
	}
	if c.HTTP.ReadTimeout <= 0 {
		return fmt.Errorf("http.read_timeout must be > 0")
	}
	if c.HTTP.WriteTimeout <= 0 {
		return fmt.Errorf("http.write_timeout must be > 0")
	}
	if c.HTTP.IdleTimeout <= 0 {
		return fmt.Errorf("http.idle_timeout must be > 0")
	}

	switch c.StorageType {
	case StorageMemory:
		if c.InMemory.InitialCapacity < 0 {
			return fmt.Errorf("inmemory.initial_capacity must be >= 0")
		}
	case StoragePostgres:
		if c.Postgres.DSN == "" {
			return fmt.Errorf("postgres.dsn is required when -storage=postgres")
		}
		if c.Postgres.MaxOpenConns <= 0 {
			return fmt.Errorf("postgres.max_open_conns must be > 0")
		}
		if c.Postgres.MaxIdleConns < 0 {
			return fmt.Errorf("postgres.max_idle_conns must be >= 0")
		}
		if c.Postgres.ConnMaxLifetime <= 0 {
			return fmt.Errorf("postgres.conn_max_lifetime must be > 0")
		}
	default:
		return fmt.Errorf("unsupported storage type %q, expected one of: %s, %s", c.StorageType, StorageMemory, StoragePostgres)
	}

	return nil
}

func (c *Config) HTTPAddr() string {
	return fmt.Sprintf(":%d", c.HTTP.Port)
}

func resolveStorageType() string {
	if *storageTypeFlag != "" {
		return *storageTypeFlag
	}

	if storageType := os.Getenv("STORAGE_TYPE"); storageType != "" {
		return storageType
	}

	return StorageMemory
}

func resolveConfigPath(storageType string) string {
	if *configPathFlag != "" {
		return *configPathFlag
	}

	if path := os.Getenv("CONFIG_PATH"); path != "" {
		return path
	}

	switch storageType {
	case StoragePostgres:
		return defaultPostgresConfigPath
	case StorageMemory:
		return defaultMemoryConfigPath
	default:
		return ""
	}
}

func readConfigFile(path string, cfg *Config) error {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("config file does not exist: %s", path)
		}

		return fmt.Errorf("stat config file %s: %w", path, err)
	}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return fmt.Errorf("read config file %s: %w", path, err)
	}

	return nil
}

func readConfigFileIfExists(path string, cfg *Config) error {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return fmt.Errorf("stat config file %s: %w", path, err)
	}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return fmt.Errorf("read config file %s: %w", path, err)
	}

	return nil
}
