package envx

import "runtime/debug"

// Version is the semantic version of the envx module.
//
// It is kept in sync with the release tag by release-please. Do not edit it
// by hand: the release workflow bumps it through a pull request.
//
// Deprecated: use BuildVersion, which reads the version embedded in the
// binary by the Go toolchain.
const Version = "1.1.1"

var readBuildInfo = debug.ReadBuildInfo

// BuildVersion returns the module version embedded in the binary.
//
// It returns "devel" for builds without module version information, such as
// "go test" and "go run" from a local checkout. It returns "unknown" when the
// build information cannot be read.
func BuildVersion() string {
	info, ok := readBuildInfo()
	if !ok || info == nil {
		return "unknown"
	}
	if info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "devel"
	}
	return info.Main.Version
}
