package envx

import "runtime/debug"

// Version is the semantic version of the envx module.
//
// It is kept in sync with the release tag by release-please. Do not edit it
// by hand: the release workflow bumps it through a pull request.
//
// Deprecated: use BuildVersion, which reads the version embedded in the
// binary by the Go toolchain.
const Version = "1.2.10"

const modulePath = "github.com/nicolasmmb/envx"

var readBuildInfo = debug.ReadBuildInfo

// BuildVersion returns the envx module version embedded in the binary.
//
// When envx is the main module, it uses the main module version. Otherwise it
// looks up envx in the module dependencies. If envx is not listed, it falls
// back to the main module version. It returns "devel" for builds without
// module version information and "unknown" when build info cannot be read.
func BuildVersion() string {
	info, ok := readBuildInfo()
	if !ok || info == nil {
		return "unknown"
	}
	if info.Main.Path == modulePath {
		return normalizeVersion(info.Main.Version)
	}
	for _, dep := range info.Deps {
		if dep.Path != modulePath {
			continue
		}
		if dep.Replace != nil && dep.Replace.Version != "" {
			return normalizeVersion(dep.Replace.Version)
		}
		return normalizeVersion(dep.Version)
	}
	return normalizeVersion(info.Main.Version)
}

func normalizeVersion(v string) string {
	if v == "" || v == "(devel)" {
		return "devel"
	}
	return v
}
