package envx

import (
	"runtime/debug"
	"testing"
)

func TestBuildVersion(t *testing.T) {
	cases := []struct {
		name string
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{"release", &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}, true, "v1.2.3"},
		{"devel", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, true, "devel"},
		{"empty", &debug.BuildInfo{}, true, "devel"},
		{"unavailable", nil, false, "unknown"},
	}

	original := readBuildInfo
	t.Cleanup(func() { readBuildInfo = original })

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			readBuildInfo = func() (*debug.BuildInfo, bool) { return tc.info, tc.ok }
			if got := BuildVersion(); got != tc.want {
				t.Fatalf("BuildVersion() = %q, want %q", got, tc.want)
			}
		})
	}
}
