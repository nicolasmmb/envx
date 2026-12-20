package envx_test

import (
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nicolasmmb/envx"
)

func TestWatchRepro_SameModTimeContentChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"PORT": 8080}`), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	oldMod := info.ModTime()

	type Config struct {
		Port int `envx:"name=PORT"`
	}

	var reloaded atomic.Int32
	loader := envx.NewLoader[Config](
		envx.WithProvider(envx.File(path)),
		envx.WithWatch(path, 10*time.Millisecond),
		envx.WithOnReload(func(old, new *Config) { reloaded.Add(1) }),
		envx.WithOnReloadError(func(error) {}),
	)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := loader.StartWatching(); err != nil {
		t.Fatalf("watch: %v", err)
	}
	defer loader.StopWatching()

	if err := os.WriteFile(path, []byte(`{"PORT": 9090}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, oldMod, oldMod); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if reloaded.Load() > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("content changed with same mtime, reload did not happen")
}

func TestWatchRepro_DeletedFileReportsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"PORT": 8080}`), 0o644); err != nil {
		t.Fatal(err)
	}

	type Config struct {
		Port int `envx:"name=PORT"`
	}

	var errs atomic.Int32
	loader := envx.NewLoader[Config](
		envx.WithProvider(envx.File(path)),
		envx.WithWatch(path, 10*time.Millisecond),
		envx.WithOnReloadError(func(error) { errs.Add(1) }),
	)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := loader.StartWatching(); err != nil {
		t.Fatalf("watch: %v", err)
	}
	defer loader.StopWatching()

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if errs.Load() > 0 {
			cfg := loader.Get()
			if cfg == nil || cfg.Port != 8080 {
				t.Fatalf("last good config must be kept after delete, got %+v", cfg)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("deleted watched file did not report an error")
}

func TestWatchRepro_RecreatedFileTriggersReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"PORT": 8080}`), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)

	type Config struct {
		Port int `envx:"name=PORT"`
	}

	var reloaded atomic.Int32
	loader := envx.NewLoader[Config](
		envx.WithProvider(envx.File(path)),
		envx.WithWatch(path, 10*time.Millisecond),
		envx.WithOnReload(func(old, new *Config) { reloaded.Add(1) }),
		envx.WithOutput(io.Discard),
	)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := loader.StartWatching(); err != nil {
		t.Fatalf("watch: %v", err)
	}
	defer loader.StopWatching()

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if err := os.WriteFile(path, []byte(`{"PORT": 9090}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// Older mtime than the original file would be ignored by mtime-based watching.
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if reloaded.Load() > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("recreated file with older mtime did not trigger reload")
}
