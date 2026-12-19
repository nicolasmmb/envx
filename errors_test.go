package envx

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type sentinelProvider struct{ err error }

func (p sentinelProvider) Values() (map[string]any, error) { return nil, p.err }

type textValue string

var errBadText = errors.New("bad text value")

func (t *textValue) UnmarshalText(b []byte) error {
	if string(b) == "bad" {
		return errBadText
	}
	*t = textValue(b)
	return nil
}

type validatingConfig struct{}

var errValidationCause = errors.New("validation cause")

func (validatingConfig) Validate() error { return errValidationCause }

func TestErrorWrapping_ParseKeepsCause(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT"`
	}

	_, err := Load[Config](WithProvider(Map(map[string]string{"PORT": "not-a-number"})))
	if !errors.Is(err, ErrParse) {
		t.Fatalf("expected ErrParse, got %v", err)
	}

	var numErr *strconv.NumError
	if !errors.As(err, &numErr) {
		t.Fatalf("expected *strconv.NumError in chain, got %v", err)
	}
}

func TestErrorWrapping_UnsupportedKindKeepsBothSentinels(t *testing.T) {
	type Config struct {
		Value complex64 `envx:"name=VALUE"`
	}

	_, err := Load[Config](WithProvider(Map(map[string]string{"VALUE": "1"})))
	if !errors.Is(err, ErrParse) {
		t.Fatalf("expected ErrParse, got %v", err)
	}
	if !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected ErrUnsupportedType, got %v", err)
	}
}

func TestErrorWrapping_ValidationKeepsCause(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	_, err := Load[Config](WithValidator(func(cfg *Config) error { return errValidationCause }))
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
	if !errors.Is(err, errValidationCause) {
		t.Fatalf("expected validation cause, got %v", err)
	}

	_, err = Load[validatingConfig]()
	if !errors.Is(err, ErrValidation) || !errors.Is(err, errValidationCause) {
		t.Fatalf("expected type validator chain, got %v", err)
	}

	var fieldErr *Error
	if !errors.As(err, &fieldErr) {
		t.Fatalf("expected *Error, got %v", err)
	}
}

func TestErrorWrapping_ProviderKeepsCause(t *testing.T) {
	cause := errors.New("provider down")
	_, err := Load[struct{ Port int }](WithProvider(sentinelProvider{err: cause}))
	if !errors.Is(err, ErrProvider) {
		t.Fatalf("expected ErrProvider, got %v", err)
	}
	if !errors.Is(err, cause) {
		t.Fatalf("expected provider cause, got %v", err)
	}
}

func TestErrorWrapping_InvalidJSONFileKeepsSyntaxError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("{invalid"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, err := Load[struct{ Port int }](WithProvider(File(path)))
	if !errors.Is(err, ErrProvider) {
		t.Fatalf("expected ErrProvider, got %v", err)
	}

	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("expected *json.SyntaxError, got %v", err)
	}
}

func TestErrorWrapping_TextUnmarshalerKeepsCause(t *testing.T) {
	type Config struct {
		Value textValue `envx:"name=VALUE"`
	}

	_, err := Load[Config](WithProvider(Map(map[string]string{"VALUE": "bad"})))
	if !errors.Is(err, ErrParse) {
		t.Fatalf("expected ErrParse, got %v", err)
	}
	if !errors.Is(err, errBadText) {
		t.Fatalf("expected text cause, got %v", err)
	}

	var fieldErr *Error
	if !errors.As(err, &fieldErr) {
		t.Fatalf("expected *Error, got %v", err)
	}
	if fieldErr.Field != "VALUE" {
		t.Fatalf("expected field VALUE, got %q", fieldErr.Field)
	}
}

func TestErrorWrapping_JSONErrorMentionsPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("{invalid"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, err := Load[struct{ Port int }](WithProvider(File(path)))
	if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) {
		t.Fatalf("expected error to mention path %q, got %v", path, err)
	}
}
