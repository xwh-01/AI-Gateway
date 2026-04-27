package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	defaultAppEnv            = "dev"
	defaultVersion           = "dev"
	defaultGatewayPort       = 8080
	defaultJobServicePort    = 8081
	defaultRequestTimeout    = 5 * time.Second
	defaultShutdownTimeout   = 10 * time.Second
	defaultReadHeaderTimeout = 2 * time.Second
	defaultReadTimeout       = 10 * time.Second
	defaultWriteTimeout      = 15 * time.Second
	defaultIdleTimeout       = 60 * time.Second
)

type Config struct {
	App    AppConfig
	Server ServerConfig
}

type AppConfig struct {
	Env     string
	Version string
}

type ServerConfig struct {
	Port              int
	RequestTimeout    time.Duration
	ShutdownTimeout   time.Duration
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

func Load() (Config, error) {
	return LoadGateway()
}

func LoadGateway() (Config, error) {
	return loadHTTPServiceConfig("GATEWAY", defaultGatewayPort)
}

func LoadJobService() (Config, error) {
	return loadHTTPServiceConfig("JOB_SERVICE", defaultJobServicePort)
}

func loadHTTPServiceConfig(prefix string, defaultPort int) (Config, error) {
	port, err := getIntEnv(prefix+"_PORT", defaultPort)
	if err != nil {
		return Config{}, err
	}

	requestTimeout, err := getDurationEnv(prefix+"_REQUEST_TIMEOUT", defaultRequestTimeout)
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := getDurationEnv(prefix+"_SHUTDOWN_TIMEOUT", defaultShutdownTimeout)
	if err != nil {
		return Config{}, err
	}

	readHeaderTimeout, err := getDurationEnv(prefix+"_READ_HEADER_TIMEOUT", defaultReadHeaderTimeout)
	if err != nil {
		return Config{}, err
	}

	readTimeout, err := getDurationEnv(prefix+"_READ_TIMEOUT", defaultReadTimeout)
	if err != nil {
		return Config{}, err
	}

	writeTimeout, err := getDurationEnv(prefix+"_WRITE_TIMEOUT", defaultWriteTimeout)
	if err != nil {
		return Config{}, err
	}

	idleTimeout, err := getDurationEnv(prefix+"_IDLE_TIMEOUT", defaultIdleTimeout)
	if err != nil {
		return Config{}, err
	}

	return Config{
		App: AppConfig{
			Env:     getEnv("APP_ENV", defaultAppEnv),
			Version: getEnv("APP_VERSION", defaultVersion),
		},
		Server: ServerConfig{
			Port:              port,
			RequestTimeout:    requestTimeout,
			ShutdownTimeout:   shutdownTimeout,
			ReadHeaderTimeout: readHeaderTimeout,
			ReadTimeout:       readTimeout,
			WriteTimeout:      writeTimeout,
			IdleTimeout:       idleTimeout,
		},
	}, nil
}

func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func getIntEnv(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be > 0", key)
	}

	return parsed, nil
}

func getDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be > 0", key)
	}

	return parsed, nil
}
