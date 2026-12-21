package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/nicolasmmb/envx"
)

// Environment is a native enum validated through EnumValues.
type Environment string

const (
	EnvironmentLocal      Environment = "local"
	EnvironmentStaging    Environment = "staging"
	EnvironmentProduction Environment = "production"
)

func (Environment) EnumValues() []string {
	return []string{
		string(EnvironmentLocal),
		string(EnvironmentStaging),
		string(EnvironmentProduction),
	}
}

// Level is a native enum validated through EnumValidator.
type Level int

const (
	LevelInfo Level = iota + 1
	LevelError
)

func (l Level) IsValid() bool { return l == LevelInfo || l == LevelError }

// Endpoint is decoded through encoding.TextUnmarshaler.
type Endpoint struct {
	Host string
}

func (e *Endpoint) UnmarshalText(text []byte) error {
	u, err := url.Parse(string(text))
	if err != nil || u.Host == "" || !strings.HasPrefix(string(text), "https://") {
		return fmt.Errorf("invalid endpoint %q", text)
	}
	e.Host = u.Host
	return nil
}

// DatabaseConfig is embedded, so its fields are promoted.
type DatabaseConfig struct {
	URL      string `envx:"name=URL,required=true,secret=true"`
	MaxConns int    `envx:"name=MAX_CONNS,default=10"`
}

type Config struct {
	Name  string      `envx:"name=NAME,default=envx"`
	Env   Environment `envx:"name=ENV,default=local"`
	Port  int         `envx:"name=PORT,default=8080"`
	Level Level       `envx:"name=LEVEL,default=1"`

	DatabaseConfig `envx:"name=DATABASE"`

	Endpoint Endpoint `envx:"name=ENDPOINT,default=https://api.example.com"`

	Features struct {
		Debug          bool     `envx:"name=DEBUG,default=false"`
		AllowedOrigins []string `envx:"name=ALLOWED_ORIGINS,default=http://localhost:3000"`
	}

	ShutdownGrace time.Duration `envx:"name=SHUTDOWN_GRACE,default=10s"`
	OptionalPool  *int          `envx:"name=OPTIONAL_POOL"`
	Extra         *struct {
		Enabled bool `envx:"name=ENABLED,default=true"`
	} `envx:"name=EXTRA"`
}

func (c *Config) Validate() error {
	if c.Port < 1024 {
		return errors.New("APP_PORT must be >= 1024")
	}
	if len(c.Features.AllowedOrigins) == 0 {
		return errors.New("APP_FEATURES_ALLOWED_ORIGINS must not be empty")
	}
	return nil
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	configPath := "example/full/config.json"

	loader := envx.NewLoader[Config](
		envx.WithSlog(logger),
		envx.WithPrefix("APP"),
		envx.WithProvider(envx.FileOptional(configPath)),
		envx.WithProvider(envx.Map(map[string]string{
			"DATABASE_MAX_CONNS": "25",
		})),
		envx.WithPrecedence(envx.PrecedenceEnvWins),
		envx.WithValidator(func(cfg *Config) error {
			if cfg.DatabaseConfig.MaxConns < 1 {
				return errors.New("APP_DATABASE_MAX_CONNS must be >= 1")
			}
			return nil
		}),
		envx.WithOnReload(func(old, new *Config) {
			logger.Info("config reloaded", "oldPort", old.Port, "newPort", new.Port)
		}),
		envx.WithOnReloadError(func(err error) {
			logger.Error("reload error", "err", err)
		}),
		envx.WithWatch(configPath, 2*time.Second),
	)

	cfg, err := loader.Load()
	if err != nil {
		var multi *envx.MultiError
		if errors.As(err, &multi) {
			logger.Error("config load failed", "errors", len(multi.Errors), "err", err)
		} else {
			logger.Error("config load failed", "err", err)
		}
		os.Exit(1)
	}

	envx.PrintTo(os.Stdout, cfg)
	fmt.Println("BuildVersion:", envx.BuildVersion())
	fmt.Printf("endpoint=%s optionalNil=%v extraEnabled=%v maxConns=%d\n",
		cfg.Endpoint.Host,
		cfg.OptionalPool == nil,
		cfg.Extra != nil && cfg.Extra.Enabled,
		cfg.DatabaseConfig.MaxConns,
	)

	// Get returns an independent copy; modifying it must not change the loader.
	view := loader.Get()
	view.Port = 1
	fmt.Printf("getCopyIsolated=%v version=%d\n", loader.Get().Port == cfg.Port, loader.Version())

	// MultiError aggregates all field errors.
	type missingConfig struct {
		A string `envx:"name=ENVX_FULL_MISSING_A,required=true"`
		B string `envx:"name=ENVX_FULL_MISSING_B,required=true"`
	}
	if _, err := envx.Load[missingConfig](); err != nil {
		var multi *envx.MultiError
		logger.Info("expected missing-field errors",
			"isMulti", errors.As(err, &multi),
			"isRequired", errors.Is(err, envx.ErrRequired),
		)
	}

	if err := loader.StartWatching(); err != nil {
		logger.Error("failed to start watcher", "err", err)
		os.Exit(1)
	}
	defer loader.StopWatching()

	fmt.Printf("Running %s on :%d (env=%s, level=%d)\n", cfg.Name, cfg.Port, cfg.Env, cfg.Level)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)
	<-sig
	fmt.Println("shutting down")
}
