package config

import (
	"testing"
	"time"
)

func TestConfig_Validate_Valid(t *testing.T) {
	cfg := Config{
		App: AppConfig{
			Name: "test", Env: "development", Port: 8080,
			ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, ShutdownTimeout: 30 * time.Second,
		},
		Database: DatabaseConfig{
			Host: "localhost", Port: 5432, User: "postgres", Password: "pw",
			Name: "testdb", SSLMode: "disable", MaxOpenConns: 25, MaxIdleConns: 5,
		},
		Cache:  CacheConfig{Host: "localhost", Port: 6379, PoolSize: 10},
		Logger: LoggerConfig{Level: "info"},
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("valid config should pass: %v", err)
	}
}

func TestConfig_Validate_MissingAppName(t *testing.T) {
	cfg := Config{
		App:      AppConfig{Env: "development", Port: 8080, ReadTimeout: 1, WriteTimeout: 1, ShutdownTimeout: 1},
		Database: DatabaseConfig{Host: "h", Port: 5432, User: "u", Name: "n", SSLMode: "disable", MaxOpenConns: 1},
		Cache:    CacheConfig{Host: "h", Port: 6379, PoolSize: 1},
		Logger:   LoggerConfig{Level: "info"},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("should fail with missing app name")
	}
}

func TestConfig_Validate_InvalidEnv(t *testing.T) {
	cfg := validConfig()
	cfg.App.Env = "staging2"

	if err := cfg.Validate(); err == nil {
		t.Error("should fail for invalid env")
	}
}

func TestConfig_Validate_PortOutOfRange(t *testing.T) {
	cfg := validConfig()
	cfg.App.Port = 0

	if err := cfg.Validate(); err == nil {
		t.Error("should fail for port 0")
	}

	cfg.App.Port = 99999
	if err := cfg.Validate(); err == nil {
		t.Error("should fail for port > 65535")
	}
}

func TestConfig_Validate_NegativeTimeouts(t *testing.T) {
	cfg := validConfig()
	cfg.App.ReadTimeout = 0

	if err := cfg.Validate(); err == nil {
		t.Error("should fail for zero read timeout")
	}
}

func TestConfig_Validate_InvalidSSLMode(t *testing.T) {
	cfg := validConfig()
	cfg.Database.SSLMode = "invalid"

	if err := cfg.Validate(); err == nil {
		t.Error("should fail for invalid sslmode")
	}
}

func TestConfig_Validate_MaxIdleExceedsMaxOpen(t *testing.T) {
	cfg := validConfig()
	cfg.Database.MaxOpenConns = 5
	cfg.Database.MaxIdleConns = 10

	if err := cfg.Validate(); err == nil {
		t.Error("should fail when idle > open conns")
	}
}

func TestConfig_Validate_InvalidLogLevel(t *testing.T) {
	cfg := validConfig()
	cfg.Logger.Level = "trace"

	if err := cfg.Validate(); err == nil {
		t.Error("should fail for invalid log level")
	}
}

func TestConfig_Validate_ProdRequiresDBPassword(t *testing.T) {
	cfg := validConfig()
	cfg.App.Env = "production"
	cfg.Database.Password = ""

	if err := cfg.Validate(); err == nil {
		t.Error("should fail in production without DB password")
	}
}

func TestConfig_Validate_MultipleErrors(t *testing.T) {
	cfg := Config{}

	err := cfg.Validate()
	if err == nil {
		t.Error("should fail with multiple errors")
	}
}

func TestAppConfig_IsProduction(t *testing.T) {
	a := AppConfig{Env: "production"}
	if !a.IsProduction() {
		t.Error("should be production")
	}
	if a.IsDevelopment() {
		t.Error("should not be development")
	}
	if a.IsStaging() {
		t.Error("should not be staging")
	}
}

func TestAppConfig_IsDevelopment(t *testing.T) {
	a := AppConfig{Env: "development"}
	if !a.IsDevelopment() {
		t.Error("should be development")
	}
}

func TestAppConfig_IsStaging(t *testing.T) {
	a := AppConfig{Env: "staging"}
	if !a.IsStaging() {
		t.Error("should be staging")
	}
}

func TestDatabaseConfig_DSN(t *testing.T) {
	d := DatabaseConfig{
		Host: "db.example.com", Port: 5432, User: "admin", Password: "secret",
		Name: "mydb", SSLMode: "require", ConnectTimeout: 10 * time.Second,
	}

	dsn := d.DSN()

	if dsn == "" {
		t.Fatal("DSN should not be empty")
	}
	if !contains(dsn, "db.example.com") {
		t.Error("DSN should contain host")
	}
	if !contains(dsn, "5432") {
		t.Error("DSN should contain port")
	}
	if !contains(dsn, "sslmode=require") {
		t.Error("DSN should contain sslmode")
	}
	if !contains(dsn, "connect_timeout=10") {
		t.Error("DSN should contain connect_timeout")
	}
}

func TestCacheConfig_Addr(t *testing.T) {
	c := CacheConfig{Host: "redis.local", Port: 6380}
	if got := c.Addr(); got != "redis.local:6380" {
		t.Errorf("Addr = %q, want %q", got, "redis.local:6380")
	}
}

func TestCORSConfig_Origins_Multiple(t *testing.T) {
	c := CORSConfig{AllowOrigins: "https://a.com, https://b.com"}
	origins := c.Origins()

	if len(origins) != 2 {
		t.Fatalf("len = %d, want 2", len(origins))
	}
	if origins[0] != "https://a.com" || origins[1] != "https://b.com" {
		t.Errorf("origins = %v", origins)
	}
}

func TestCORSConfig_Origins_Empty(t *testing.T) {
	c := CORSConfig{AllowOrigins: ""}
	origins := c.Origins()

	if len(origins) != 1 || origins[0] != "*" {
		t.Errorf("empty should default to *, got %v", origins)
	}
}

func TestCORSConfig_Origins_WithSpaces(t *testing.T) {
	c := CORSConfig{AllowOrigins: " a.com , b.com "}
	origins := c.Origins()

	if len(origins) != 2 || origins[0] != "a.com" || origins[1] != "b.com" {
		t.Errorf("should trim spaces, got %v", origins)
	}
}

func TestCORSConfig_Headers_Default(t *testing.T) {
	c := CORSConfig{AllowHeaders: ""}
	headers := c.Headers()

	if len(headers) < 3 {
		t.Errorf("default headers too short: %v", headers)
	}
}

func TestCORSConfig_Methods_Default(t *testing.T) {
	c := CORSConfig{AllowMethods: ""}
	methods := c.Methods()

	if len(methods) != 3 {
		t.Errorf("default methods len = %d, want 3", len(methods))
	}
}

func validConfig() Config {
	return Config{
		App: AppConfig{
			Name: "test", Env: "development", Port: 8080,
			ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, ShutdownTimeout: 30 * time.Second,
		},
		Database: DatabaseConfig{
			Host: "localhost", Port: 5432, User: "postgres", Password: "pw",
			Name: "testdb", SSLMode: "disable", MaxOpenConns: 25, MaxIdleConns: 5,
		},
		Cache:  CacheConfig{Host: "localhost", Port: 6379, PoolSize: 10},
		Logger: LoggerConfig{Level: "info"},
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
