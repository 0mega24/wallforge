// Package version holds the build version of wallforge.
package version

import (
	"runtime/debug"
	"strings"
)

// Set by -ldflags -X in the Makefile and goreleaser. Empty in a plain go build.
var (
	Version string
	Commit  string
	Date    string
)

// String is the version for --version. Without -ldflags it uses the module version that
// go install records, or "dev".
func String() string {
	v := Version
	if v == "" {
		v = "dev"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			v = info.Main.Version
		}
	}
	var extra []string
	for _, s := range []string{Commit, Date} {
		if s != "" {
			extra = append(extra, s)
		}
	}
	if len(extra) > 0 {
		v += " (" + strings.Join(extra, ", ") + ")"
	}
	return v
}
