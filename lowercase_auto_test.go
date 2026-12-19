package envx_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/nicolasmmb/envx"
)

func TestLowercase_AutoFieldRejectsLowercaseMap(t *testing.T) {
	type Config struct {
		Port int `envx:"default=8080"`
	}

	_, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"port": "9000"})))
	if !errors.Is(err, envx.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for lowercase key without name tag, got %v", err)
	}
}

func TestLowercase_AutoFieldRejectsLowercaseDotEnv(t *testing.T) {
	type Config struct {
		Port int `envx:"default=8080"`
	}

	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("port=9000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := envx.Load[Config](envx.WithProvider(envx.File(path)))
	if !errors.Is(err, envx.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for lowercase .env key without name tag, got %v", err)
	}
}

func TestLowercase_AutoFieldRejectsLowercaseEnv(t *testing.T) {
	type Config struct {
		Port int `envx:"default=8080"`
	}

	t.Setenv("port", "9000")
	_, err := envx.Load[Config]()
	if !errors.Is(err, envx.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for lowercase env without name tag, got %v", err)
	}
}

func TestLowercase_AutoFieldAcceptsScreamingKey(t *testing.T) {
	type Config struct {
		Port int `envx:"default=8080"`
	}

	cfg, err := envx.Load[Config](
		envx.WithPrefix("API"),
		envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})),
	)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("PORT=9000 must fill Port, got %d", cfg.Port)
	}

	cfg, err = envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"PORT": "9100"})))
	if err != nil {
		t.Fatalf("load without prefix: %v", err)
	}
	if cfg.Port != 9100 {
		t.Fatalf("PORT=9100 must fill Port, got %d", cfg.Port)
	}
}

func TestLowercase_NameTagMatchesExactLowercase(t *testing.T) {
	type Config struct {
		Port int `envx:"name=port,default=8080"`
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"port": "9000"})))
	if err != nil {
		t.Fatalf("load from Map: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("Map port=9000 must fill name=port, got %d", cfg.Port)
	}

	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("port=9100\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = envx.Load[Config](envx.WithProvider(envx.File(path)))
	if err != nil {
		t.Fatalf("load from .env: %v", err)
	}
	if cfg.Port != 9100 {
		t.Fatalf(".env port=9100 must fill name=port, got %d", cfg.Port)
	}

	t.Setenv("port", "9200")
	cfg, err = envx.Load[Config]()
	if err != nil {
		t.Fatalf("load from env: %v", err)
	}
	if cfg.Port != 9200 {
		t.Fatalf("env port=9200 must fill name=port, got %d", cfg.Port)
	}
}

func TestLowercase_NameTagDoesNotMatchOtherCase(t *testing.T) {
	type Config struct {
		Port int `envx:"name=port,default=8080"`
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 8080 {
		t.Fatalf("PORT must not match name=port; expected default 8080, got %d", cfg.Port)
	}

	type RequiredConfig struct {
		Port int `envx:"name=port,required=true"`
	}
	_, err = envx.Load[RequiredConfig](envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})))
	if !errors.Is(err, envx.ErrRequired) {
		t.Fatalf("expected ErrRequired when exact key is missing, got %v", err)
	}
}

func TestLowercase_NameTagLowercaseWithPrefix(t *testing.T) {
	type Config struct {
		Port int `envx:"name=port,default=8080"`
	}

	cfg, err := envx.Load[Config](
		envx.WithPrefix("API"),
		envx.WithProvider(envx.Map(map[string]string{"port": "9000"})),
	)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("prefix + name=port must match API_port, got %d", cfg.Port)
	}
}

func TestLowercase_NameTagMixedCaseExact(t *testing.T) {
	type Config struct {
		Value int `envx:"name=MyKey,default=1"`
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"MyKey": "2"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Value != 2 {
		t.Fatalf("MyKey=2 must fill name=MyKey, got %d", cfg.Value)
	}
}

func TestLowercase_NameTagRejectsLowercaseMapForUppercaseName(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	_, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"port": "9000"})))
	if !errors.Is(err, envx.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for lowercase provider key with name=PORT, got %v", err)
	}
}

func TestLowercase_NameTagLowercaseEnvForUppercaseNameIsMissing(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,required=true"`
	}

	t.Setenv("port", "9000")
	_, err := envx.Load[Config]()
	if !errors.Is(err, envx.ErrRequired) {
		t.Fatalf("expected ErrRequired for wrong-case env with name=PORT, got %v", err)
	}
}

func TestLowercase_MissingOptionalValueIsNotError(t *testing.T) {
	type Config struct {
		Port int `envx:"name=port"`
	}

	cfg, err := envx.Load[Config]()
	if err != nil {
		t.Fatalf("optional missing value must not error: %v", err)
	}
	if cfg.Port != 0 {
		t.Fatalf("Port = %d", cfg.Port)
	}
}

func TestLowercase_JSONFollowsSameRule(t *testing.T) {
	type AutoConfig struct {
		Port int `envx:"default=8080"`
	}

	writeJSON := func(content string) string {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	cfg, err := envx.Load[AutoConfig](envx.WithProvider(envx.File(writeJSON(`{"PORT": 9000}`))))
	if err != nil {
		t.Fatalf("uppercase JSON key: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("PORT=9000 must fill Port, got %d", cfg.Port)
	}

	_, err = envx.Load[AutoConfig](envx.WithProvider(envx.File(writeJSON(`{"port": 9000}`))))
	if !errors.Is(err, envx.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for lowercase JSON key without name, got %v", err)
	}

	type NamedConfig struct {
		Port int `envx:"name=port,default=8080"`
	}

	namedCfg, err := envx.Load[NamedConfig](envx.WithProvider(envx.File(writeJSON(`{"port": 9100}`))))
	if err != nil {
		t.Fatalf("lowercase JSON key with name=port: %v", err)
	}
	if namedCfg.Port != 9100 {
		t.Fatalf("port=9100 must fill name=port, got %d", namedCfg.Port)
	}

	namedCfg, err = envx.Load[NamedConfig](envx.WithProvider(envx.File(writeJSON(`{"PORT": 9200}`))))
	if err != nil {
		t.Fatalf("uppercase JSON key with name=port: %v", err)
	}
	if namedCfg.Port != 8080 {
		t.Fatalf("PORT must not match name=port, got %d", namedCfg.Port)
	}
}

func TestLowercase_JSONNestedKeysExact(t *testing.T) {
	type Server struct {
		Port int `envx:"name=port,default=8080"`
	}
	type Config struct {
		Server Server
	}

	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"server": {"port": 9000}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := envx.Load[Config](envx.WithProvider(envx.File(path)))
	if !errors.Is(err, envx.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for lowercase nested JSON key without name, got %v", err)
	}

	if err := os.WriteFile(path, []byte(`{"SERVER": {"port": 9000}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := envx.Load[Config](envx.WithProvider(envx.File(path)))
	if err != nil {
		t.Fatalf("load SERVER_port: %v", err)
	}
	if cfg.Server.Port != 9000 {
		t.Fatalf("SERVER_port must fill nested name=port, got %d", cfg.Server.Port)
	}
}
