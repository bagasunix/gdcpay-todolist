package config

import "testing"

func TestCORSConfig_Headers_Custom(t *testing.T) {
	c := CORSConfig{AllowHeaders: "X-Custom, X-Another"}
	headers := c.Headers()

	if len(headers) != 2 {
		t.Fatalf("len = %d, want 2", len(headers))
	}
	if headers[0] != "X-Custom" || headers[1] != "X-Another" {
		t.Errorf("headers = %v", headers)
	}
}

func TestCORSConfig_Methods_Custom(t *testing.T) {
	c := CORSConfig{AllowMethods: "GET, POST, PATCH, DELETE"}
	methods := c.Methods()

	if len(methods) != 4 {
		t.Fatalf("len = %d, want 4", len(methods))
	}
	if methods[2] != "PATCH" {
		t.Errorf("methods[2] = %q, want PATCH", methods[2])
	}
}

func TestConfig_Validate_ProdWithPassword(t *testing.T) {
	cfg := validConfig()
	cfg.App.Env = "production"
	cfg.Database.Password = "secure-pw"

	if err := cfg.Validate(); err != nil {
		t.Errorf("production with password should pass: %v", err)
	}
}

func TestConfig_Validate_ZeroIdleConns(t *testing.T) {
	cfg := validConfig()
	cfg.Database.MaxIdleConns = 0

	if err := cfg.Validate(); err != nil {
		t.Errorf("zero idle conns should be valid: %v", err)
	}
}

func TestConfig_Validate_CachePortOutOfRange(t *testing.T) {
	cfg := validConfig()
	cfg.Cache.Port = 0

	if err := cfg.Validate(); err == nil {
		t.Error("should fail for cache port 0")
	}
}

func TestConfig_Validate_CachePoolSizeZero(t *testing.T) {
	cfg := validConfig()
	cfg.Cache.PoolSize = 0

	if err := cfg.Validate(); err == nil {
		t.Error("should fail for zero pool size")
	}
}
