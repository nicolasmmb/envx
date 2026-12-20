package envx

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"
)

type anyProvider map[string]any

func (p anyProvider) Values() (map[string]any, error) { return map[string]any(p), nil }

type namedInt int

func TestNumericConversion_AllNumericKinds(t *testing.T) {
	type Config struct {
		Int     int     `envx:"name=INT"`
		Int8    int8    `envx:"name=INT8"`
		Uint    uint    `envx:"name=UINT"`
		Uint8   uint8   `envx:"name=UINT8"`
		Float32 float32 `envx:"name=FLOAT32"`
		Float64 float64 `envx:"name=FLOAT64"`
	}

	cfg, err := Load[Config](WithProvider(anyProvider{
		"INT":     int32(-3),
		"INT8":    float64(12),
		"UINT":    int(7),
		"UINT8":   uint64(9),
		"FLOAT32": int8(2),
		"FLOAT64": uint16(4),
	}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Int != -3 || cfg.Int8 != 12 || cfg.Uint != 7 || cfg.Uint8 != 9 || cfg.Float32 != 2 || cfg.Float64 != 4 {
		t.Fatalf("unexpected values: %+v", cfg)
	}
}

func TestNumericConversion_StringsAndNamedTypes(t *testing.T) {
	type Config struct {
		Int   int     `envx:"name=INT"`
		Uint  uint    `envx:"name=UINT"`
		Float float64 `envx:"name=FLOAT"`
	}

	cfg, err := Load[Config](WithProvider(anyProvider{
		"INT":   "42",
		"UINT":  "13",
		"FLOAT": "2.5",
	}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Int != 42 || cfg.Uint != 13 || cfg.Float != 2.5 {
		t.Fatalf("unexpected values: %+v", cfg)
	}

	var i int
	if err := setIntValue(reflect.ValueOf(&i).Elem(), namedInt(5)); err != nil {
		t.Fatalf("named int: %v", err)
	}
	if i != 5 {
		t.Fatalf("expected 5, got %d", i)
	}
}

func TestNumericConversion_RejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		val  any
		fv   func() reflect.Value
		set  func(reflect.Value, any) error
	}{
		{"int8 overflow", 128, func() reflect.Value { return reflect.ValueOf(new(int8)).Elem() }, setIntValue},
		{"int from uint64 overflow", uint64(math.MaxUint64), func() reflect.Value { return reflect.ValueOf(new(int64)).Elem() }, setIntValue},
		{"int fractional", 1.5, func() reflect.Value { return reflect.ValueOf(new(int64)).Elem() }, setIntValue},
		{"int NaN", math.NaN(), func() reflect.Value { return reflect.ValueOf(new(int64)).Elem() }, setIntValue},
		{"int Inf", math.Inf(1), func() reflect.Value { return reflect.ValueOf(new(int64)).Elem() }, setIntValue},
		{"uint negative", -1, func() reflect.Value { return reflect.ValueOf(new(uint64)).Elem() }, setUintValue},
		{"uint negative float", -1.5, func() reflect.Value { return reflect.ValueOf(new(uint64)).Elem() }, setUintValue},
		{"uint8 overflow", 256, func() reflect.Value { return reflect.ValueOf(new(uint8)).Elem() }, setUintValue},
		{"uint NaN", math.NaN(), func() reflect.Value { return reflect.ValueOf(new(uint64)).Elem() }, setUintValue},
		{"uint Inf", math.Inf(1), func() reflect.Value { return reflect.ValueOf(new(uint64)).Elem() }, setUintValue},
		{"float NaN", math.NaN(), func() reflect.Value { return reflect.ValueOf(new(float64)).Elem() }, setFloatValue},
		{"float Inf", math.Inf(-1), func() reflect.Value { return reflect.ValueOf(new(float64)).Elem() }, setFloatValue},
		{"float string NaN", "NaN", func() reflect.Value { return reflect.ValueOf(new(float64)).Elem() }, setFloatValue},
		{"float32 overflow", 1e40, func() reflect.Value { return reflect.ValueOf(new(float32)).Elem() }, setFloatValue},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.set(tc.fv(), tc.val); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestNumericConversion_ErrorsAreParseErrors(t *testing.T) {
	type Config struct {
		Port int `envx:"name=PORT"`
	}

	_, err := Load[Config](WithProvider(anyProvider{"PORT": 1.5}))
	if !errors.Is(err, ErrParse) {
		t.Fatalf("expected ErrParse, got %v", err)
	}
}

func TestNumericConversion_DurationAcceptsNumericKinds(t *testing.T) {
	type Config struct {
		D time.Duration `envx:"name=D"`
	}

	cases := []any{int(5), int32(5), uint(5), uint64(5), float32(5), float64(5), time.Duration(5), int64(5), "5ns"}
	for _, val := range cases {
		cfg, err := Load[Config](WithProvider(anyProvider{"D": val}))
		if err != nil {
			t.Fatalf("duration value %T(%v): %v", val, val, err)
		}
		if cfg.D != 5 {
			t.Fatalf("duration value %T(%v) = %v, want 5ns", val, val, cfg.D)
		}
	}

	if _, err := Load[Config](WithProvider(anyProvider{"D": 1.5})); !errors.Is(err, ErrParse) {
		t.Fatalf("expected ErrParse for fractional duration, got %v", err)
	}
	neg, err := Load[Config](WithProvider(anyProvider{"D": -1}))
	if err != nil || neg.D != -1 {
		t.Fatalf("negative duration: cfg=%v err=%v", neg, err)
	}
}
