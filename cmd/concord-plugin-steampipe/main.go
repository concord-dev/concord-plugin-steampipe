// Command concord-plugin-steampipe wraps the Steampipe CLI as a Concord plugin.
package main

import (
	"os"

	"github.com/concord-dev/concord-plugin-steampipe/internal/steampipe"

	plugin "github.com/concord-dev/concord-plugin-sdk/plugin"
)

func main() {
	plugin.Serve(steampipe.New(steampipe.Config{
		Binary:    steampipe.ResolveBinary(),
		Workspace: os.Getenv("CONCORD_STEAMPIPE_WORKSPACE"),
	}))
}
