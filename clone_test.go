package envx

import "testing"

func TestDeepCopy(t *testing.T) {
	type inner struct{ Name string }
	type config struct {
		Ptr   *inner
		Slice []int
		Map   map[string]*inner
		Arr   [2]*inner
		Any   any
		Plain string
	}

	src := &config{
		Ptr:   &inner{Name: "a"},
		Slice: []int{1, 2},
		Map:   map[string]*inner{"k": {Name: "b"}},
		Arr:   [2]*inner{{Name: "c"}, {Name: "d"}},
		Any:   &inner{Name: "e"},
		Plain: "x",
	}

	dst := deepCopy(src)
	if dst == src {
		t.Fatal("expected new pointer")
	}
	dst.Ptr.Name = "changed"
	dst.Slice[0] = 9
	dst.Map["k"].Name = "changed"
	dst.Arr[0].Name = "changed"
	dst.Any.(*inner).Name = "changed"
	dst.Plain = "y"

	if src.Ptr.Name != "a" || src.Slice[0] != 1 || src.Map["k"].Name != "b" || src.Arr[0].Name != "c" || src.Any.(*inner).Name != "e" || src.Plain != "x" {
		t.Fatalf("source mutated: %+v", src)
	}
	if deepCopy[config](nil) != nil {
		t.Fatal("expected nil copy for nil input")
	}

	var nilSlice *struct {
		S []int
		P *int
	}
	dstNil := deepCopy(nilSlice)
	if dstNil != nil {
		t.Fatal("expected nil pointer copy")
	}
	empty := deepCopy(&struct {
		S []int
		P *int
	}{})
	if empty.S != nil || empty.P != nil {
		t.Fatalf("nil fields must stay nil: %+v", empty)
	}
	// Pointer to nil struct and cyclic pointer safety are not required for config types.
	if got := deepCopy(&struct{}{}); got == nil {
		t.Fatal("expected non-nil copy")
	}
	if got := deepCopy((*int)(nil)); got != nil {
		t.Fatal("expected nil pointer to int")
	}
}
