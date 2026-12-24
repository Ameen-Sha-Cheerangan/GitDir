// Package version provides build-time version metadata.
// Values are injected via -ldflags at build time.
package version

import (
	"fmt"
	"runtime/debug"
)

// These variables are set at build time (see .goreleaser.yaml) using:
//
//	go build -ldflags "-X github.com/Ameen-Sha-Cheerangan/GitDir/internal/version.tag=v1.0.0"
var (
	tag    = "dev"
	commit = "none"
)

// String returns the human-readable version string.
func String() string {
	if tag == "dev" {
		// Binaries built by "go install" have no ldflags, but Go records the
		// module version.
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}
	}
	return fmt.Sprintf("%s (commit: %s)", tag, commit)
}
