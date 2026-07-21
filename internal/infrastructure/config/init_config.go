package config

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type AppConfig struct {
	Name            string        `yaml:"name"             env:"APP_NAME"             env-default:"altura-api"`
	Env             string        `yaml:"env"              env:"APP_ENV"              env-default:"development"`
	Port            int           `yaml:"port"             env:"APP_PORT"             env-default:"8080"`
	Debug           bool          `yaml:"debug"            env:"APP_DEBUG"            env-default:"false"`
	ReadTimeout     time.Duration `yaml:"read_timeout"     env:"APP_READ_TIMEOUT"     env-default:"10s"`
	WriteTimeout    time.Duration `yaml:"write_timeout"    env:"APP_WRITE_TIMEOUT"    env-default:"10s"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env:"APP_SHUTDOWN_TIMEOUT" env-default:"30s"`
}

type DatabaseConfig struct {
	Host            string        `yaml:"host"              env:"DB_HOST"              env-default:"localhost"`
	Port            int           `yaml:"port"              env:"DB_PORT"              env-default:"5432"`
	User            string        `yaml:"user"              env:"DB_USER"              env-default:"postgres"`
	Password        string        `yaml:"password"          env:"DB_PASSWORD"`
	Name            string        `yaml:"name"              env:"DB_NAME"              env-default:"spe-test"`
	SSLMode         string        `yaml:"sslmode"           env:"DB_SSLMODE"           env-default:"disable"`
	MaxOpenConns    int           `yaml:"max_open_conns"    env:"DB_MAX_OPEN_CONNS"    env-default:"25"`
	MaxIdleConns    int           `yaml:"max_idle_conns"    env:"DB_MAX_IDLE_CONNS"    env-default:"5"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env:"DB_CONN_MAX_LIFETIME" env-default:"5m"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time" env:"DB_CONN_MAX_IDLE_TIME" env-default:"1m"`
	ConnectTimeout  time.Duration `yaml:"connect_timeout"   env:"DB_CONNECT_TIMEOUT"   env-default:"10s"`
}

type CacheConfig struct {
	Host         string        `yaml:"host"          env:"REDIS_HOST"          env-default:"localhost"`
	Port         int           `yaml:"port"          env:"REDIS_PORT"          env-default:"6379"`
	Password     string        `yaml:"password"      env:"REDIS_PASSWORD"`
	DB           int           `yaml:"db"            env:"REDIS_DB"            env-default:"0"`
	PoolSize     int           `yaml:"pool_size"     env:"REDIS_POOL_SIZE"     env-default:"10"`
	DialTimeout  time.Duration `yaml:"dial_timeout"  env:"REDIS_DIAL_TIMEOUT"  env-default:"5s"`
	ReadTimeout  time.Duration `yaml:"read_timeout"  env:"REDIS_READ_TIMEOUT"  env-default:"3s"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"REDIS_WRITE_TIMEOUT" env-default:"3s"`
}

type LoggerConfig struct {
	Level string `yaml:"level" env:"LOG_LEVEL" env-default:"info"`
}

type AuthConfig struct {
	JWTSecret    string        `yaml:"jwt_secret"      env:"JWT_SECRET"       env-default:"change-me-in-production"`
	TokenExpiry  time.Duration `yaml:"token_expiry"    env:"JWT_TOKEN_EXPIRY" env-default:"24h"`
	SignatureKey string        `yaml:"signature_key"   env:"SIGNATURE_KEY"`
}

type RateLimitConfig struct {
	PublicRate  float64       `yaml:"public_rate"  env:"RATE_PUBLIC_RATE"  env-default:"20"`
	PublicBurst int           `yaml:"public_burst" env:"RATE_PUBLIC_BURST" env-default:"40"`
	AgentLimit  int           `yaml:"agent_limit"  env:"RATE_AGENT_LIMIT"  env-default:"300"`
	AgentWindow time.Duration `yaml:"agent_window" env:"RATE_AGENT_WINDOW" env-default:"1m"`
}

type AsynqConfig struct {
	MonitorPort     int    `yaml:"monitor_port"     env:"ASYNQ_MONITOR_PORT"     env-default:"9090"`
	MonitorUser     string `yaml:"monitor_user"     env:"ASYNQ_MONITOR_USER"     env-default:"admin"`
	MonitorPassword string `yaml:"monitor_password" env:"ASYNQ_MONITOR_PASSWORD"`
}

type CORSConfig struct {
	AllowOrigins string `yaml:"allow_origins" env:"CORS_ALLOW_ORIGINS" env-default:"*"`
	AllowHeaders string `yaml:"allow_headers" env:"CORS_ALLOW_HEADERS" env-default:"Origin,Content-Type,Accept,Authorization,X-Requested-With,X-Signature"`
	AllowMethods string `yaml:"allow_methods" env:"CORS_ALLOW_METHODS" env-default:"GET,POST,OPTIONS"`
}

// Origins returns the parsed list of allowed origins.
func (c *CORSConfig) Origins() []string {
	if c.AllowOrigins == "" {
		return []string{"*"}
	}
	parts := strings.Split(c.AllowOrigins, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			origins = append(origins, p)
		}
	}
	return origins
}

// Headers returns the parsed list of allowed headers.
func (c *CORSConfig) Headers() []string {
	if c.AllowHeaders == "" {
		return []string{"Origin", "Content-Type", "Accept", "Authorization"}
	}
	parts := strings.Split(c.AllowHeaders, ",")
	headers := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			headers = append(headers, p)
		}
	}
	return headers
}

// Methods returns the parsed list of allowed methods.
func (c *CORSConfig) Methods() []string {
	if c.AllowMethods == "" {
		return []string{"GET", "POST", "OPTIONS"}
	}
	parts := strings.Split(c.AllowMethods, ",")
	methods := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			methods = append(methods, p)
		}
	}
	return methods
}

type Config struct {
	App       AppConfig       `yaml:"app"`
	Database  DatabaseConfig  `yaml:"database"`
	Cache     CacheConfig     `yaml:"cache"`
	Logger    LoggerConfig    `yaml:"logger"`
	Auth      AuthConfig      `yaml:"auth"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
	Asynq     AsynqConfig     `yaml:"asynq"`
	CORS      CORSConfig      `yaml:"cors"`
}

func (a *AppConfig) IsProduction() bool {
	return a.Env == "production"
}
func (a *AppConfig) IsDevelopment() bool {
	return a.Env == "development"
}
func (a *AppConfig) IsStaging() bool {
	return a.Env == "staging"
}

var (
	validEnvs = map[string]bool{
		"development": true,
		"staging":     true,
		"production":  true,
	}
	validSSLModes = map[string]bool{
		"disable": true, "require": true, "verify-ca": true, "verify-full": true,
	}
	validLogLevels = map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true, "fatal": true,
	}
)

func (cfg *Config) Validate() error {
	var errs []error
	if cfg.App.Name == "" {
		errs = append(errs, errors.New("app.name is required"))
	}
	if !validEnvs[cfg.App.Env] {
		errs = append(errs, fmt.Errorf("app.env %q must be one of: development, staging, production", cfg.App.Env))
	}
	if cfg.App.Port < 1 || cfg.App.Port > 65535 {
		errs = append(errs, fmt.Errorf("app.port %d is out of range (1-65535)", cfg.App.Port))
	}
	if cfg.App.ReadTimeout <= 0 {
		errs = append(errs, errors.New("app.read_timeout must be positive"))
	}
	if cfg.App.WriteTimeout <= 0 {
		errs = append(errs, errors.New("app.write_timeout must be positive"))
	}
	if cfg.App.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("app.shutdown_timeout must be positive"))
	}

	if cfg.Database.Host == "" {
		errs = append(errs, errors.New("database.host is required"))
	}
	if cfg.Database.Port < 1 || cfg.Database.Port > 65535 {
		errs = append(errs, fmt.Errorf("database.port %d is out of range (1-65535)", cfg.Database.Port))
	}
	if cfg.Database.User == "" {
		errs = append(errs, errors.New("database.user is required"))
	}
	if cfg.Database.Password == "" && cfg.App.IsProduction() {
		errs = append(errs, errors.New("database.password is required in production"))
	}
	if cfg.Database.Name == "" {
		errs = append(errs, errors.New("database.name is required"))
	}
	if !validSSLModes[cfg.Database.SSLMode] {
		errs = append(errs, fmt.Errorf("database.sslmode %q must be one of: disable, require, verify-ca, verify-full", cfg.Database.SSLMode))
	}
	if cfg.Database.MaxOpenConns < 1 {
		errs = append(errs, errors.New("database.max_open_conns must be at least 1"))
	}
	if cfg.Database.MaxIdleConns < 0 {
		errs = append(errs, errors.New("database.max_idle_conns must be non-negative"))
	}
	if cfg.Database.MaxIdleConns > cfg.Database.MaxOpenConns {
		errs = append(errs, errors.New("database.max_idle_conns must not exceed max_open_conns"))
	}

	if cfg.Cache.Host == "" {
		errs = append(errs, errors.New("cache.host is required"))
	}
	if cfg.Cache.Port < 1 || cfg.Cache.Port > 65535 {
		errs = append(errs, fmt.Errorf("cache.port %d is out of range (1-65535)", cfg.Cache.Port))
	}
	if cfg.Cache.PoolSize < 1 {
		errs = append(errs, errors.New("cache.pool_size must be at least 1"))
	}

	if !validLogLevels[cfg.Logger.Level] {
		errs = append(errs, fmt.Errorf("logger.level %q must be one of: debug, info, warn, error, fatal", cfg.Logger.Level))
	}

	return errors.Join(errs...)
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("read env: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return &cfg, nil
}

func (d *DatabaseConfig) DSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   fmt.Sprintf("%s:%d", d.Host, d.Port),
		Path:   d.Name,
	}
	q := u.Query()
	q.Set("sslmode", d.SSLMode)
	q.Set("connect_timeout", strconv.Itoa(int(d.ConnectTimeout.Seconds())))
	u.RawQuery = q.Encode()
	return u.String()
}

func (c *CacheConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
