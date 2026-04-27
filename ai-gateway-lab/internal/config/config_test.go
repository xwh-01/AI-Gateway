package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("APP_VERSION", "")
	t.Setenv("GATEWAY_PORT", "")
	t.Setenv("GATEWAY_REQUEST_TIMEOUT", "")
	t.Setenv("GATEWAY_SHUTDOWN_TIMEOUT", "")
	t.Setenv("GATEWAY_READ_HEADER_TIMEOUT", "")
	t.Setenv("GATEWAY_READ_TIMEOUT", "")
	t.Setenv("GATEWAY_WRITE_TIMEOUT", "")
	t.Setenv("GATEWAY_IDLE_TIMEOUT", "")

	cfg, err := LoadGateway()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Server.Port != defaultGatewayPort {
		t.Fatalf("expected default port %d, got %d", defaultGatewayPort, cfg.Server.Port)
	}

	if cfg.App.Version != defaultVersion {
		t.Fatalf("expected default version %q, got %q", defaultVersion, cfg.App.Version)
	}
}

func TestLoadGatewayFromEnvironment(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_VERSION", "v9.9.9")
	t.Setenv("GATEWAY_PORT", "9090")
	t.Setenv("GATEWAY_REQUEST_TIMEOUT", "7s")
	t.Setenv("GATEWAY_SHUTDOWN_TIMEOUT", "11s")
	t.Setenv("GATEWAY_READ_HEADER_TIMEOUT", "1s")
	t.Setenv("GATEWAY_READ_TIMEOUT", "8s")
	t.Setenv("GATEWAY_WRITE_TIMEOUT", "9s")
	t.Setenv("GATEWAY_IDLE_TIMEOUT", "30s")

	cfg, err := LoadGateway()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.App.Env != "test" || cfg.App.Version != "v9.9.9" {
		t.Fatalf("unexpected app config: %+v", cfg.App)
	}

	if cfg.Server.Port != 9090 {
		t.Fatalf("expected 9090, got %d", cfg.Server.Port)
	}

	if cfg.Server.RequestTimeout != 7*time.Second {
		t.Fatalf("expected 7s, got %s", cfg.Server.RequestTimeout)
	}
}

func TestLoadJobServiceFromEnvironment(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_VERSION", "v1.0.0")
	t.Setenv("JOB_SERVICE_PORT", "9091")
	t.Setenv("JOB_SERVICE_REQUEST_TIMEOUT", "6s")
	t.Setenv("JOB_SERVICE_SHUTDOWN_TIMEOUT", "12s")
	t.Setenv("JOB_SERVICE_READ_HEADER_TIMEOUT", "2s")
	t.Setenv("JOB_SERVICE_READ_TIMEOUT", "7s")
	t.Setenv("JOB_SERVICE_WRITE_TIMEOUT", "9s")
	t.Setenv("JOB_SERVICE_IDLE_TIMEOUT", "40s")

	cfg, err := LoadJobService()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Server.Port != 9091 {
		t.Fatalf("expected 9091, got %d", cfg.Server.Port)
	}

	if cfg.Server.RequestTimeout != 6*time.Second {
		t.Fatalf("expected 6s, got %s", cfg.Server.RequestTimeout)
	}
}

func TestLoadInvalidDurationFails(t *testing.T) {
	t.Setenv("GATEWAY_REQUEST_TIMEOUT", "bad")

	if _, err := LoadGateway(); err == nil {
		t.Fatal("expected invalid duration error")
	}
}
