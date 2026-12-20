package envx

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestPlanFor_CacheReusesPlan(t *testing.T) {
	type inner struct {
		URL string `envx:"name=URL,default=http://localhost"`
	}
	type Config struct {
		Name  string `envx:"name=NAME,default=svc"`
		Inner inner
	}

	t1 := reflect.TypeFor[Config]()
	p1, err := planFor(t1)
	if err != nil {
		t.Fatalf("planFor: %v", err)
	}
	p2, err := planFor(t1)
	if err != nil {
		t.Fatalf("planFor second: %v", err)
	}
	if p1 != p2 {
		t.Fatal("expected cached plan pointer to be reused")
	}

	defaults := planDefaults(p1)
	if defaults["NAME"] != "svc" || defaults["INNER_URL"] != "http://localhost" {
		t.Fatalf("unexpected defaults: %#v", defaults)
	}
	if len(p1.fields) != 2 || p1.fields[1].kind != planNested || len(p1.fields[1].plan.fields) != 1 {
		t.Fatalf("unexpected plan: %#v", p1)
	}
}

func TestPlanFor_Concurrent(t *testing.T) {
	type a struct {
		Value int `envx:"name=VALUE,default=1"`
	}
	type b struct {
		Other string `envx:"name=OTHER"`
	}

	types := []reflect.Type{reflect.TypeFor[a](), reflect.TypeFor[b]()}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				tp := types[(i+j)%len(types)]
				if _, err := planFor(tp); err != nil {
					t.Errorf("planFor: %v", err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestPlan_RecursiveTypeReturnsError(t *testing.T) {
	type recursive struct {
		Next *recursive `envx:"name=NEXT"`
	}

	_, err := planFor(reflect.TypeFor[recursive]())
	if !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected ErrUnsupportedType for recursive type, got %v", err)
	}
	if !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("expected recursive in message, got %v", err)
	}
}

func TestPlan_LowercaseNameAllowed(t *testing.T) {
	type Config struct {
		Port int `envx:"name=port,default=8080"`
	}

	plan, err := planFor(reflect.TypeFor[Config]())
	if err != nil {
		t.Fatalf("planFor: %v", err)
	}
	if len(plan.fields) != 1 || plan.fields[0].key != "port" {
		t.Fatalf("expected exact lowercase key, got %#v", plan.fields[0])
	}
	if got := planDefaults(plan)["port"]; got != "8080" {
		t.Fatalf("default port = %q", got)
	}
}

func TestPrint_NestedPointer(t *testing.T) {
	type DB struct {
		URL string `envx:"name=URL"`
	}
	type Config struct {
		DB   *DB
		Port int `envx:"name=PORT"`
	}

	cfg := &Config{DB: &DB{URL: "postgres://x"}, Port: 8080}
	var buf bytes.Buffer
	PrintTo(&buf, cfg)
	out := buf.String()
	if !strings.Contains(out, "DB:") || !strings.Contains(out, "URL") || !strings.Contains(out, "postgres://x") {
		t.Fatalf("unexpected PrintTo output:\n%s", out)
	}

	var bufNil bytes.Buffer
	PrintTo(&bufNil, &Config{Port: 1})
	if !strings.Contains(bufNil.String(), "<nil>") {
		t.Fatalf("expected nil pointer marker in output:\n%s", bufNil.String())
	}
}
