package envx_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nicolasmmb/envx"
)

func writeTempEnv(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDotEnvRepro_ExportPrefix(t *testing.T) {
	type Config struct {
		Port int `envx:"name=ENVX_A12_EXPORT_PORT"`
	}
	path := writeTempEnv(t, "export ENVX_A12_EXPORT_PORT=9090\n")
	cfg, err := envx.Load[Config](envx.WithProvider(envx.File(path)))
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if cfg.Port != 9090 {
		t.Fatalf("export prefix not parsed, got %d", cfg.Port)
	}
}

func TestDotEnvRepro_InlineComment(t *testing.T) {
	type Config struct {
		Port int `envx:"name=ENVX_A12_COMMENT_PORT"`
	}
	path := writeTempEnv(t, "ENVX_A12_COMMENT_PORT=9090 # server port\n")
	cfg, err := envx.Load[Config](envx.WithProvider(envx.File(path)))
	if err != nil {
		t.Fatalf("inline comment not parsed: %v", err)
	}
	if cfg.Port != 9090 {
		t.Fatalf("Port = %d", cfg.Port)
	}
}

func TestDotEnvRepro_InlineCommentKeepsHashInValue(t *testing.T) {
	type Config struct {
		URL string `envx:"name=ENVX_A12_URL"`
	}
	path := writeTempEnv(t, "ENVX_A12_URL=postgres://u:p#frag # comment\n")
	cfg, err := envx.Load[Config](envx.WithProvider(envx.File(path)))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.URL != "postgres://u:p#frag" {
		t.Fatalf("URL = %q", cfg.URL)
	}
}

func TestFileRepro_MissingFileReturnsError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.json")
	provider := envx.File(missing)
	_, err := provider.Values()
	if err == nil {
		t.Fatal("File returned no error for missing file")
	}
	if !strings.Contains(err.Error(), "missing.json") {
		t.Fatalf("error must mention path, got %v", err)
	}
}

func TestFileRepro_OptionalMissingIsEmpty(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.json")
	vals, err := envx.FileOptional(missing).Values()
	if err != nil || vals != nil {
		t.Fatalf("expected nil, nil for optional missing file, got %v, %v", vals, err)
	}
}

func TestDotEnvRepro_QuotedValueAndExportComment(t *testing.T) {
	type Config struct {
		Port int    `envx:"name=ENVX_A12_Q_PORT"`
		Name string `envx:"name=ENVX_A12_Q_NAME"`
	}
	path := writeTempEnv(t, "export ENVX_A12_Q_PORT=\"8080\" # porta\nexport ENVX_A12_Q_NAME='my # app'\n")
	cfg, err := envx.Load[Config](envx.WithProvider(envx.File(path)))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 8080 || cfg.Name != "my # app" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
