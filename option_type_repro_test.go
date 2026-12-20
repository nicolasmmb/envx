package envx_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nicolasmmb/envx"
)

type reproConfigA struct {
	Port int `envx:"name=PORT,default=8080"`
}

type reproConfigB struct {
	Port int `envx:"name=PORT,default=8080"`
}

func TestOptionTypeRepro_OnReloadWrongTypeReturnsError(t *testing.T) {
	called := false
	_, err := envx.Load[reproConfigA](
		envx.WithOnReload(func(old, new *reproConfigB) { called = true }),
	)
	if err == nil {
		t.Fatalf("WithOnReload with wrong type returned nil error")
	}
	if !errors.Is(err, envx.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption, got %v", err)
	}
	if called {
		t.Fatal("callback must not run")
	}
	msg := err.Error()
	if !strings.Contains(msg, "WithOnReload") || !strings.Contains(msg, "reproConfigB") || !strings.Contains(msg, "reproConfigA") {
		t.Fatalf("expected option name and both types in message, got %q", msg)
	}
}

func TestOptionTypeRepro_LoaderOnReloadWrongTypeReturnsError(t *testing.T) {
	loader := envx.NewLoader[reproConfigA](
		envx.WithOnReload(func(old, new *reproConfigB) {}),
	)
	_, err := loader.Load()
	if err == nil {
		t.Fatal("Loader.Load accepted WithOnReload with wrong type")
	}
	if !errors.Is(err, envx.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption, got %v", err)
	}
}

func TestOptionTypeRepro_ValidatorWrongTypeReturnsError(t *testing.T) {
	_, err := envx.Load[reproConfigA](
		envx.WithValidator(func(cfg *reproConfigB) error { return nil }),
	)
	if !errors.Is(err, envx.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption for validator type mismatch, got %v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "WithValidator") || !strings.Contains(msg, "reproConfigB") || !strings.Contains(msg, "reproConfigA") {
		t.Fatalf("expected option name and both types in message, got %q", msg)
	}
}

func TestOptionTypeRepro_MatchingTypesWork(t *testing.T) {
	var seen int
	cfg, err := envx.Load[reproConfigA](
		envx.WithValidator(func(cfg *reproConfigA) error { return nil }),
		envx.WithOnReload(func(old, new *reproConfigA) { seen++ }),
	)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != 8080 || seen != 0 {
		t.Fatalf("unexpected result: cfg=%+v seen=%d", cfg, seen)
	}
}

func TestOptionTypeRepro_StartWatchingWrongTypeReturnsError(t *testing.T) {
	loader := envx.NewLoader[reproConfigA](
		envx.WithOnReload(func(old, new *reproConfigB) {}),
		envx.WithWatch("/tmp/whatever", 10*time.Millisecond),
	)
	err := loader.StartWatching()
	if !errors.Is(err, envx.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption, got %v", err)
	}
}

func TestOptionTypeRepro_WatchEmptyPathReturnsError(t *testing.T) {
	type Config struct {
		Port int `envx:"default=8080"`
	}

	loader := envx.NewLoader[Config](envx.WithWatch("", time.Second))
	if err := loader.StartWatching(); !errors.Is(err, envx.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption for empty watch path, got %v", err)
	}
}
