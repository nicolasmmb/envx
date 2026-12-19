package envx_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/nicolasmmb/envx"
)

type failingValues struct{}

func (failingValues) Values() (map[string]any, error) { return nil, errors.New("provider boom") }

func TestWatchErrorsRepro_NoPathReturnsError(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	loader := envx.NewLoader[Config]()
	if _, err := loader.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := loader.StartWatching(); err == nil {
		t.Fatal("StartWatching without WithWatch returned nil")
	}
}

func TestWatchErrorsRepro_InvalidIntervalCheckedBeforeLoad(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	loader := envx.NewLoader[Config](
		envx.WithProvider(failingValues{}),
		envx.WithWatch("/tmp/whatever", 0),
	)
	err := loader.StartWatching()
	if err == nil || !strings.Contains(err.Error(), "interval") {
		t.Fatalf("expected interval validation error before provider load, got %v", err)
	}
}
