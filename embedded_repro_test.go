package envx_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/nicolasmmb/envx"
)

type ReproDatabase struct {
	URL string `envx:"name=URL,required=true"`
}

type ReproEmbedded struct {
	ReproDatabase
	Port int `envx:"name=PORT,default=8080"`
}

func TestEmbeddedRepro_UsesPromotedKeys(t *testing.T) {
	cfg, err := envx.Load[ReproEmbedded](envx.WithProvider(envx.Map(map[string]string{"URL": "postgres://db"})))
	if err != nil {
		t.Fatalf("embedded struct field not promoted: %v", err)
	}
	if cfg.URL != "postgres://db" {
		t.Fatalf("URL = %q", cfg.URL)
	}
}

func TestEmbedded_WithNameTag(t *testing.T) {
	type Config struct {
		ReproDatabase `envx:"name=BASE"`
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"BASE_URL": "postgres://db"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.URL != "postgres://db" {
		t.Fatalf("URL = %q", cfg.URL)
	}
}

func TestEmbedded_Pointer(t *testing.T) {
	type Config struct {
		*ReproDatabase
		Port int `envx:"name=PORT,default=8080"`
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"URL": "postgres://ptr"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.ReproDatabase == nil || cfg.URL != "postgres://ptr" {
		t.Fatalf("expected embedded pointer allocated with URL, got %+v", cfg.ReproDatabase)
	}

	empty, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{})))
	if err != nil {
		t.Fatalf("load without embedded keys: %v", err)
	}
	if empty.ReproDatabase != nil {
		t.Fatalf("expected nil embedded pointer without keys, got %+v", empty.ReproDatabase)
	}
}

func TestEmbedded_NonAnonymousStillPrefixed(t *testing.T) {
	type Config struct {
		DB ReproDatabase
	}

	if _, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"URL": "x"}))); err == nil {
		t.Fatal("expected non-anonymous nested struct to require DB_URL")
	}
	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"DB_URL": "postgres://nested"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.DB.URL != "postgres://nested" {
		t.Fatalf("URL = %q", cfg.DB.URL)
	}
}

func TestEmbedded_DefaultsAndPrint(t *testing.T) {
	type Defaults struct {
		Host string `envx:"name=HOST,default=localhost"`
	}
	type Config struct {
		Defaults
		Port int `envx:"name=PORT,default=8080"`
	}

	cfg, err := envx.Load[Config]()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Host != "localhost" {
		t.Fatalf("Host = %q", cfg.Host)
	}

	var buf bytes.Buffer
	envx.PrintTo(&buf, cfg)
	out := buf.String()
	if !strings.Contains(out, "HOST") || strings.Contains(out, "Defaults:") {
		t.Fatalf("expected inlined embedded fields in PrintTo, got:\n%s", out)
	}
}

type unexportedBase struct {
	URL  string `envx:"name=URL,required=true"`
	Port int    `envx:"name=PORT,default=5432"`
}

type configWithUnexported struct {
	unexportedBase
}

func TestEmbedded_UnexportedPromotesFields(t *testing.T) {
	cfg, err := envx.Load[configWithUnexported](envx.WithProvider(envx.Map(map[string]string{"URL": "postgres://hidden"})))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.URL != "postgres://hidden" {
		t.Fatalf("URL = %q", cfg.URL)
	}
	if cfg.Port != 5432 {
		t.Fatalf("default Port = %d, want 5432", cfg.Port)
	}

	_, err = envx.Load[configWithUnexported]()
	if !errors.Is(err, envx.ErrRequired) {
		t.Fatalf("expected ErrRequired for unexported embedded field, got %v", err)
	}

	var buf bytes.Buffer
	envx.PrintTo(&buf, cfg)
	if !strings.Contains(buf.String(), "URL") {
		t.Fatalf("expected URL in PrintTo output:\n%s", buf.String())
	}
}

type configWithUnexportedPointer struct {
	*unexportedBase
}

func TestEmbedded_UnexportedPointerReturnsError(t *testing.T) {
	_, err := envx.Load[configWithUnexportedPointer](envx.WithProvider(envx.Map(map[string]string{"URL": "postgres://ptr"})))
	if !errors.Is(err, envx.ErrUnsupportedType) {
		t.Fatalf("expected ErrUnsupportedType for unexported embedded pointer, got %v", err)
	}
	if !strings.Contains(err.Error(), "unexported embedded pointer") {
		t.Fatalf("expected clear error, got %v", err)
	}
}
