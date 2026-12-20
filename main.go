// Command sidestep copies the current project into ~/.sidestep/<project>/<name> so agents can
// work on isolated full copies.
package main

import (
	"os"
	"runtime/debug"
	"strings"

	"github.com/brachkow/sidestep/internal/cli"
)

// version can be set at build time with -ldflags "-X main.version=...".
var version = ""

// Without -ldflags, Go stamps the module version (go install ...@v1.2.3) or a pseudo-version
// derived from the git checkout into the build info.
func resolveVersion() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return ""
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}

func main() {
	os.Exit(cli.Execute(resolveVersion()))
}
