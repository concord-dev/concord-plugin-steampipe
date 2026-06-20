This dir is populated by the release workflow before `go build -tags bundled`.
At dev time it contains only this README; the bundled-build embeds whatever
the workflow drops in (steampipe-<goos>-<goarch>).
