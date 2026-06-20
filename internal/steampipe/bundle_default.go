//go:build !bundled

package steampipe

// bundledBinaryPath always returns "" in non-bundled builds (dev). The plugin
// resolves steampipe via env or PATH instead.
func bundledBinaryPath() string { return "" }

func bundledBinaryVersion() string { return "" }
