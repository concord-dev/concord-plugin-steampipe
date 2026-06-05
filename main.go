package main

import (
	"os"

	plugin "github.com/concord-dev/concord/pkg/plugin"
)

func main() {
	cfg := Config{
		Binary:    envOr("CONCORD_STEAMPIPE_BIN", "steampipe"),
		Workspace: os.Getenv("CONCORD_STEAMPIPE_WORKSPACE"),
	}
	plugin.Serve(newCollector(cfg))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
