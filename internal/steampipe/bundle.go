//go:build bundled

package steampipe

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

//go:embed bundled
var bundledFS embed.FS

const bundledSteampipeVersion = "v0.24.0"

// bundledBinaryPath returns the on-disk path of an embedded steampipe
// binary, extracting it to the user cache dir on first use. The embedded
// asset is named bundled/steampipe-<goos>-<goarch>. Returns "" when no
// matching binary is embedded for the current platform.
func bundledBinaryPath() string {
	asset := fmt.Sprintf("bundled/steampipe-%s-%s", runtime.GOOS, runtime.GOARCH)
	data, err := fs.ReadFile(bundledFS, asset)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	dir := filepath.Join(cacheRoot(), bundledSteampipeVersion+"-"+hex.EncodeToString(sum[:6]))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	binPath := filepath.Join(dir, "steampipe")
	if existing, err := os.Stat(binPath); err == nil && existing.Size() == int64(len(data)) {
		return binPath
	}
	tmp, err := os.CreateTemp(dir, ".steampipe.*")
	if err != nil {
		return ""
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return ""
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return ""
	}
	if err := tmp.Close(); err != nil {
		return ""
	}
	if err := os.Rename(tmpPath, binPath); err != nil {
		return ""
	}
	return binPath
}

func bundledBinaryVersion() string { return bundledSteampipeVersion }

func cacheRoot() string {
	if cache, err := os.UserCacheDir(); err == nil {
		return filepath.Join(cache, "concord-plugin-steampipe")
	}
	return filepath.Join(os.TempDir(), "concord-plugin-steampipe")
}
