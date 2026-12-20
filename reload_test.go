package envx

import (
	"bytes"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type sequenceProvider struct {
	mu     sync.Mutex
	values []string
}

func (p *sequenceProvider) Values() (map[string]any, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.values) == 0 {
		return map[string]any{"ENVX_SEQ_PORT": "0"}, nil
	}
	v := p.values[0]
	p.values = p.values[1:]
	return map[string]any{"ENVX_SEQ_PORT": v}, nil
}

func newReloadOptions(t *testing.T, opts ...Option) *options {
	t.Helper()
	o := defaultOptions()
	for _, opt := range opts {
		opt(o)
	}
	return o
}

func TestReloadConfig_CallbackIsSerialAndOrdered(t *testing.T) {
	type Config struct {
		Port int `envx:"name=ENVX_SEQ_PORT,default=0"`
	}

	provider := &sequenceProvider{values: []string{"1", "2", "3"}}
	var mu sync.Mutex
	var transitions []string
	var active, maxActive int

	loader := NewLoader[Config](
		WithProvider(provider),
		WithOnReload(func(old, new *Config) {
			mu.Lock()
			active++
			if active > maxActive {
				maxActive = active
			}
			transitions = append(transitions, strconv.Itoa(old.Port)+">"+strconv.Itoa(new.Port))
			mu.Unlock()
			mu.Lock()
			active--
			mu.Unlock()
		}),
	)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	o := newReloadOptions(t, WithProvider(provider))

	loader.reloadConfig(o)
	loader.reloadConfig(o)

	mu.Lock()
	defer mu.Unlock()
	if maxActive != 1 {
		t.Fatalf("expected callbacks to be serial, max active = %d", maxActive)
	}
	if strings.Join(transitions, ",") != "1>2,2>3" {
		t.Fatalf("unexpected transition order: %v", transitions)
	}
	if loader.Version() != 3 {
		t.Fatalf("expected version 3, got %d", loader.Version())
	}
}

func TestReloadConfig_CallbackCanCallGet(t *testing.T) {
	type Config struct {
		Port int `envx:"name=ENVX_SEQ_PORT,default=0"`
	}

	provider := &sequenceProvider{values: []string{"1", "2"}}
	var seen int
	var loader *Loader[Config]
	loader = NewLoader[Config](
		WithProvider(provider),
		WithOnReload(func(old, new *Config) {
			seen = loader.Get().Port
			_ = loader.Version()
		}),
	)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	o := newReloadOptions(t, WithProvider(provider))
	loader.reloadConfig(o)

	if seen != 2 {
		t.Fatalf("expected callback to see new port 2 via Get, got %d", seen)
	}
}

func TestReloadConfig_CallbackPanicIsRecovered(t *testing.T) {
	type Config struct {
		Port int `envx:"name=ENVX_SEQ_PORT,default=0"`
	}

	provider := &sequenceProvider{values: []string{"1", "2"}}
	var logBuf bytes.Buffer
	var reloadErr error
	calls := 0
	loader := NewLoader[Config](
		WithProvider(provider),
		WithOutput(&logBuf),
		WithOnReload(func(old, new *Config) {
			calls++
			if calls == 1 {
				panic("boom")
			}
		}),
		WithOnReloadError(func(err error) { reloadErr = err }),
	)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	o := newReloadOptions(t, WithProvider(provider), WithOutput(&logBuf), WithOnReloadError(func(err error) { reloadErr = err }))

	loader.reloadConfig(o)

	if reloadErr == nil || !strings.Contains(reloadErr.Error(), "boom") {
		t.Fatalf("expected panic error, got %v", reloadErr)
	}
	if !strings.Contains(logBuf.String(), "panic") {
		t.Fatalf("expected panic log, got %q", logBuf.String())
	}
	if loader.Get().Port != 2 || loader.Version() != 2 {
		t.Fatalf("config must update even when callback panics: port=%d version=%d", loader.Get().Port, loader.Version())
	}

	// The loader keeps working after a callback panic.
	loader.reloadConfig(o)
	if calls != 2 || loader.Get().Port != 0 {
		t.Fatalf("expected second reload after panic, calls=%d port=%d", calls, loader.Get().Port)
	}
}

func TestReloadConfig_UnchangedConfigSkipsCallback(t *testing.T) {
	type Config struct {
		Port int `envx:"name=ENVX_SEQ_PORT,default=0"`
	}

	provider := &sequenceProvider{values: []string{"1", "1"}}
	calls := 0
	loader := NewLoader[Config](
		WithProvider(provider),
		WithOnReload(func(old, new *Config) { calls++ }),
	)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	o := newReloadOptions(t, WithProvider(provider))
	loader.reloadConfig(o)

	if calls != 0 {
		t.Fatalf("expected no callback for unchanged config, got %d", calls)
	}
	if loader.Version() != 1 {
		t.Fatalf("expected version 1, got %d", loader.Version())
	}
}

type countingProvider struct {
	mu sync.Mutex
	n  int
}

func (p *countingProvider) Values() (map[string]any, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.n++
	return map[string]any{"ENVX_SEQ_PORT": strconv.Itoa(p.n)}, nil
}

func TestReloadConfig_ConcurrentCallsAreSerialized(t *testing.T) {
	type Config struct {
		Port int `envx:"name=ENVX_SEQ_PORT,default=0"`
	}

	provider := &countingProvider{}
	var mu sync.Mutex
	active, maxActive, calls := 0, 0, 0

	loader := NewLoader[Config](
		WithProvider(provider),
		WithOnReload(func(old, new *Config) {
			mu.Lock()
			active++
			if active > maxActive {
				maxActive = active
			}
			mu.Unlock()
			time.Sleep(2 * time.Millisecond)
			mu.Lock()
			calls++
			active--
			mu.Unlock()
		}),
	)
	if _, err := loader.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	o := newReloadOptions(t, WithProvider(provider))

	const n = 8
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			loader.reloadConfig(o)
		}()
	}
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	if maxActive != 1 {
		t.Fatalf("expected serialized callbacks, max active = %d", maxActive)
	}
	if calls != n {
		t.Fatalf("expected %d callbacks, got %d", n, calls)
	}
	if loader.Version() != n+1 {
		t.Fatalf("expected version %d, got %d", n+1, loader.Version())
	}
}
