package envx_test

import (
	"testing"

	"github.com/nicolasmmb/envx"
)

func TestGetRepro_MutationDoesNotAffectLoader(t *testing.T) {
	type Nested struct {
		Host string `envx:"name=HOST,default=localhost"`
	}
	type Config struct {
		Port   int      `envx:"name=PORT,default=8080"`
		Tags   []string `envx:"name=TAGS,default=a,b"`
		Nested Nested
	}

	loader := envx.NewLoader[Config]()
	if _, err := loader.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}

	first := loader.Get()
	first.Port = 9999
	first.Tags[0] = "mutated"
	first.Nested.Host = "evil"

	second := loader.Get()
	if second.Port != 8080 || second.Tags[0] != "a" || second.Nested.Host != "localhost" {
		t.Fatalf("Get exposes internal mutable state: %+v", second)
	}
	if first == second {
		t.Fatal("Get returns the same pointer")
	}
}
