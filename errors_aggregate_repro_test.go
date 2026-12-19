package envx_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/nicolasmmb/envx"
)

type reproMode string

func (reproMode) EnumValues() []string { return []string{"a", "b"} }

func TestMultiErrorRepro_CollectsAllFields(t *testing.T) {
	type Nested struct {
		URL string `envx:"name=URL,required=true"`
	}
	type Config struct {
		Port     int       `envx:"name=PORT"`
		Required string    `envx:"name=REQUIRED,required=true"`
		Mode     reproMode `envx:"name=MODE"`
		Nested   Nested
	}

	_, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{
		"PORT": "not-a-number",
		"MODE": "invalid",
	})))
	if err == nil {
		t.Fatal("expected error")
	}

	msg := err.Error()
	for _, key := range []string{"PORT", "REQUIRED", "MODE", "NESTED_URL"} {
		if !strings.Contains(msg, key) {
			t.Fatalf("error does not report field %s: %v", key, err)
		}
	}
}

func TestMultiError_Behavior(t *testing.T) {
	type Config struct {
		Port     int    `envx:"name=PORT,required=true"`
		Required string `envx:"name=REQUIRED,required=true"`
	}

	// Single error stays *envx.Error.
	_, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"PORT": "80", "REQUIRED": "ok"})))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"PORT": "80"})))
	var single *envx.Error
	if !errors.As(err, &single) {
		t.Fatalf("expected single *envx.Error, got %T %v", err, err)
	}
	var multi *envx.MultiError
	if errors.As(err, &multi) {
		t.Fatalf("expected no MultiError for one error, got %v", err)
	}

	// Multiple errors return *envx.MultiError with stable order.
	_, err = envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{})))
	multi = nil
	if !errors.As(err, &multi) {
		t.Fatalf("expected *envx.MultiError, got %T %v", err, err)
	}
	if len(multi.Errors) != 2 {
		t.Fatalf("expected 2 errors, got %d: %v", len(multi.Errors), err)
	}
	if !errors.Is(err, envx.ErrRequired) {
		t.Fatalf("expected ErrRequired in chain, got %v", err)
	}
	first, _ := multi.Errors[0].(*envx.Error)
	second, _ := multi.Errors[1].(*envx.Error)
	if first == nil || second == nil || first.Field != "PORT" || second.Field != "REQUIRED" {
		t.Fatalf("expected declaration order PORT then REQUIRED, got %v", multi.Errors)
	}
	if !strings.Contains(err.Error(), "2 errors") {
		t.Fatalf("expected error count in message, got %q", err.Error())
	}
}

func TestMultiError_ValidatorSkippedOnStructuralError(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT"`
	}
	called := false
	_, err := envx.Load[Config](
		envx.WithProvider(envx.Map(map[string]string{"PORT": "bad"})),
		envx.WithValidator(func(cfg *Config) error { called = true; return nil }),
	)
	if err == nil {
		t.Fatal("expected error")
	}
	if called {
		t.Fatal("validator must not run when parse has errors")
	}
}
