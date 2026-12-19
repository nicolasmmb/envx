package envx_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nicolasmmb/envx"
)

func TestKeyRule_UppercaseProviderKeyWorks(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("PORT=9000 must override default PORT=8080, got %d", cfg.Port)
	}
}

func TestKeyRule_LowercaseMapKeyReturnsError(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	_, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"port": "9000"})))
	if err == nil {
		t.Fatal("expected error for lowercase provider key")
	}
	if !errors.Is(err, envx.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey, got %v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, `"port"`) || !strings.Contains(msg, "SCREAMING_SNAKE_CASE") {
		t.Fatalf("expected clear message with key and rule, got %q", msg)
	}
}

func TestKeyRule_LowercaseDotEnvKeyReturnsError(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("port=9000\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := envx.Load[Config](envx.WithProvider(envx.File(path)))
	if !errors.Is(err, envx.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for lowercase .env key, got %v", err)
	}
}

func TestKeyRule_LowercaseMapKeyWithPrefixReturnsError(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	_, err := envx.Load[Config](
		envx.WithPrefix("API"),
		envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})),
	)
	if err != nil {
		t.Fatalf("load uppercase prefixed key: %v", err)
	}

	_, err = envx.Load[Config](
		envx.WithPrefix("API"),
		envx.WithProvider(envx.Map(map[string]string{"port": "9000"})),
	)
	if !errors.Is(err, envx.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for lowercase prefixed key, got %v", err)
	}
}

func TestKeyRule_WithPrefixUppercaseKey(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	cfg, err := envx.Load[Config](
		envx.WithPrefix("API"),
		envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})),
	)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("API_PORT must match name=PORT with prefix, got %d", cfg.Port)
	}
}

func TestKeyRule_EnvOverridesMap(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	t.Setenv("PORT", "7000")
	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 7000 {
		t.Fatalf("env PORT must win over custom provider, got %d", cfg.Port)
	}

	cfg, err = envx.Load[Config](
		envx.WithPrecedence(envx.PrecedenceCustomWins),
		envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})),
	)
	if err != nil {
		t.Fatalf("load custom wins: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("custom provider must win with PrecedenceCustomWins, got %d", cfg.Port)
	}
}

func TestKeyRule_UnrelatedLowercaseEnvVarIsIgnored(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	t.Setenv("lowercase_unrelated_var", "x")
	cfg, err := envx.Load[Config]()
	if err != nil {
		t.Fatalf("unrelated lowercase env var must not fail load: %v", err)
	}
	if cfg.Port != 8080 {
		t.Fatalf("Port = %d", cfg.Port)
	}
}

func TestKeyRule_LowercaseNameTagMatchesExact(t *testing.T) {
	type Config struct {
		Port int `envx:"name=port,default=8080"`
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"port": "9000"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("port=9000 must match name=port, got %d", cfg.Port)
	}

	cfg, err = envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})))
	if err != nil {
		t.Fatalf("load uppercase: %v", err)
	}
	if cfg.Port != 8080 {
		t.Fatalf("PORT must not match name=port, got %d", cfg.Port)
	}
}

func TestKeyRule_NestedLowercaseNameTagExact(t *testing.T) {
	type Server struct {
		Port int `envx:"name=port,default=8080"`
	}
	type Config struct {
		Server Server
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"SERVER_port": "9000"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Server.Port != 9000 {
		t.Fatalf("SERVER_port=9000 must match nested name=port, got %d", cfg.Server.Port)
	}
}

func TestKeyRule_ValidNames(t *testing.T) {
	type Config struct {
		Port     int `envx:"name=PORT"`
		Database int `envx:"name=DATABASE_URL_2"`
		Single   int `envx:"name=A"`
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{
		"PORT":           "1",
		"DATABASE_URL_2": "2",
		"A":              "3",
	})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 1 || cfg.Database != 2 || cfg.Single != 3 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
