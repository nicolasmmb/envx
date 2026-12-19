package envx_test

import (
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/nicolasmmb/envx"
)

type blockingValuesProvider struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (p *blockingValuesProvider) Values() (map[string]any, error) {
	p.once.Do(func() { close(p.entered) })
	<-p.release
	return map[string]any{"PORT": "9090"}, nil
}

func TestStartWatchingRepro_GetNotBlockedByInitialLoad(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}

	provider := &blockingValuesProvider{
		entered: make(chan struct{}),
		release: make(chan struct{}),
	}
	loader := envx.NewLoader[Config](
		envx.WithProvider(provider),
		envx.WithWatch(path, 10*time.Millisecond),
		envx.WithOutput(io.Discard),
	)

	startErr := make(chan error, 1)
	go func() { startErr <- loader.StartWatching() }()

	select {
	case <-provider.entered:
	case <-time.After(time.Second):
		close(provider.release)
		t.Fatal("provider was not called")
	}

	getResult := make(chan *Config, 1)
	go func() { getResult <- loader.Get() }()

	blocked := false
	select {
	case <-getResult:
	case <-time.After(250 * time.Millisecond):
		blocked = true
	}

	close(provider.release)
	if err := <-startErr; err != nil {
		t.Fatalf("StartWatching: %v", err)
	}
	if blocked {
		loader.StopWatching()
		t.Fatal("Get blocked while StartWatching loaded the initial config")
	}
	loader.StopWatching()

	cfg := loader.Get()
	if cfg == nil {
		t.Fatal("expected loaded config")
	}
	if cfg.Port != 9090 {
		t.Fatalf("Port = %d", cfg.Port)
	}
	if loader.Version() != 1 {
		t.Fatalf("Version = %d", loader.Version())
	}
}
