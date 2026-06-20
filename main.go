package main

import (
	"os"

	plugin "github.com/concord-dev/concord-plugin-sdk/plugin"
)

func main() {
	plugin.Serve(newCollector(Config{
		Binary:    resolveBinary(),
		Workspace: os.Getenv("CONCORD_STEAMPIPE_WORKSPACE"),
	}))
}

// resolveBinary picks the steampipe binary path with the order:
//  1. CONCORD_STEAMPIPE_BIN env override.
//  2. Bundled binary (only present in builds tagged `bundled`).
//  3. "steampipe" — resolved via PATH at exec time.
func resolveBinary() string {
	if v := os.Getenv("CONCORD_STEAMPIPE_BIN"); v != "" {
		return v
	}
	if v := bundledBinaryPath(); v != "" {
		return v
	}
	return "steampipe"
}
