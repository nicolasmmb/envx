package envx_test

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/nicolasmmb/envx"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	fn()

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestLoggerRepro_DefaultIsSilent(t *testing.T) {
	type Config struct {
		Legacy string `envx:"name=LEGACY,deprecated=true"`
	}

	out := captureStdout(t, func() {
		if _, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"LEGACY": "x"}))); err != nil {
			t.Fatalf("load: %v", err)
		}
	})

	if strings.TrimSpace(out) != "" {
		t.Fatalf("BUG CONFIRMED: default logger wrote to stdout: %q", out)
	}
}

func TestLoggerRepro_WithLoggerNilIsSilent(t *testing.T) {
	type Config struct {
		Legacy string `envx:"name=LEGACY,deprecated=true"`
	}

	out := captureStdout(t, func() {
		if _, err := envx.Load[Config](
			envx.WithLogger(nil),
			envx.WithProvider(envx.Map(map[string]string{"LEGACY": "x"})),
		); err != nil {
			t.Fatalf("load: %v", err)
		}
	})

	if strings.TrimSpace(out) != "" {
		t.Fatalf("WithLogger(nil) wrote to stdout: %q", out)
	}
}

func TestLoggerRepro_WithSlog(t *testing.T) {
	type Config struct {
		Legacy string `envx:"name=LEGACY,deprecated=true"`
	}

	var buf strings.Builder
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	if _, err := envx.Load[Config](
		envx.WithSlog(logger),
		envx.WithProvider(envx.Map(map[string]string{"LEGACY": "x"})),
	); err != nil {
		t.Fatalf("load: %v", err)
	}
	if !strings.Contains(buf.String(), "deprecated key used") {
		t.Fatalf("expected slog output, got %q", buf.String())
	}
}

func TestLoggerRepro_NilWritersAreSilent(t *testing.T) {
	type Config struct {
		Legacy string `envx:"name=LEGACY,deprecated=true"`
	}

	out := captureStdout(t, func() {
		if _, err := envx.Load[Config](
			envx.WithSlog(nil),
			envx.WithProvider(envx.Map(map[string]string{"LEGACY": "x"})),
		); err != nil {
			t.Fatalf("load: %v", err)
		}
	})
	if out != "" {
		t.Fatalf("WithSlog(nil) wrote %q", out)
	}

	if _, err := envx.Load[Config](
		envx.WithOutput(nil),
		envx.WithProvider(envx.Map(map[string]string{"LEGACY": "x"})),
	); err != nil {
		t.Fatalf("load: %v", err)
	}
}

func TestLoggerRepro_LastOptionWins(t *testing.T) {
	type Config struct {
		Legacy string `envx:"name=LEGACY,deprecated=true"`
	}

	var buf bytes.Buffer
	if _, err := envx.Load[Config](
		envx.WithOutput(io.Discard),
		envx.WithOutput(&buf),
		envx.WithProvider(envx.Map(map[string]string{"LEGACY": "x"})),
	); err != nil {
		t.Fatalf("load: %v", err)
	}
	if !strings.Contains(buf.String(), "deprecated key used") {
		t.Fatalf("expected buffer log, got %q", buf.String())
	}
}
