package cache

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	// AppDataDirName is the cache directory name under the platform-specific data root.
	AppDataDirName    = "licenser"
	maxCacheAgeInDays = 30
	metaFile          = "cache_meta.json"
	defaultTarballURL = "https://api.github.com/repos/github/choosealicense.com/tarball/gh-pages"
)

var tarballURL = defaultTarballURL

// setTarballURL overrides the tarball URL (used in tests).
func setTarballURL(url string) {
	tarballURL = url
}

type meta struct {
	FetchedAt time.Time `json:"fetched_at"`
}

// DataDir returns the directory where licenser stores cached license data.
// Uses XDG_DATA_HOME/licenser if set, otherwise platform-specific defaults.
func DataDir() (string, error) {
	// Honor XDG_DATA_HOME when set: $XDG_DATA_HOME/licenser
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, AppDataDirName), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home directory: %w", err)
	}

	var baseDir string
	switch runtime.GOOS {
	// For macOS, use ~/Library/Application Support/licenser
	case "darwin":
		baseDir = filepath.Join(home, "Library", "Application Support")
	// For Windows, use %LOCALAPPDATA%\licenser if available, otherwise fallback to %USERPROFILE%\AppData\Local\licenser
	case "windows":
		// Prefer LOCALAPPDATA when available.
		if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
			baseDir = dir
			break
		}
		baseDir = filepath.Join(home, "AppData", "Local")
	// For Linux and other Unix-like systems, use ~/.local/share/licenser
	default:
		baseDir = filepath.Join(home, ".local", "share")
	}

	return filepath.Join(baseDir, AppDataDirName), nil
}

// EnsureData checks if cached data exists and is fresh. If not, it fetches
// license data from GitHub. Returns the cache directory path.
func EnsureData(ctx context.Context) (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}

	if hasData(dir) && !IsStale(dir) {
		return dir, nil
	}

	if err := FetchLicenses(ctx, dir); err != nil {
		// If we have stale data, use it rather than failing
		if hasData(dir) {
			return dir, nil
		}
		return "", err
	}

	return dir, nil
}

// IsStale returns true if the cached data is older than 30 days.
func IsStale(dir string) bool {
	m, err := readMeta(dir)
	if err != nil {
		return true
	}
	return time.Since(m.FetchedAt) > time.Duration(maxCacheAgeInDays)*24*time.Hour
}

// FetchLicenses downloads license data from the GitHub choosealicense.com repo.
func FetchLicenses(ctx context.Context, dir string) (err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create cache dir: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", tarballURL, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("fetch licenses: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close response body: %w", cerr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch licenses: HTTP %d", resp.StatusCode)
	}

	if err := extractTarball(resp.Body, dir); err != nil {
		return fmt.Errorf("extract licenses: %w", err)
	}

	return writeMeta(dir)
}

// LicenseCount returns the number of .txt files in the cache directory.
func LicenseCount(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".txt") {
			count++
		}
	}
	return count
}

func hasData(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".txt") {
			return true
		}
	}
	return false
}

func extractTarball(r io.Reader, dir string) (err error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("gzip reader: %w", err)
	}
	defer func() {
		if cerr := gz.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close gzip reader: %w", cerr)
		}
	}()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("tar read: %w", err)
		}

		if hdr.Typeflag != tar.TypeReg {
			continue
		}

		// Extract _licenses/*.txt files
		name := hdr.Name
		if isLicenseFile(name) {
			base := filepath.Base(name)
			if err := writeFile(filepath.Join(dir, base), tr); err != nil {
				return err
			}
			continue
		}

		// Extract _data/rules.yml
		if isRulesFile(name) {
			if err := writeFile(filepath.Join(dir, "rules.yml"), tr); err != nil {
				return err
			}
		}
	}
	return nil
}

func isLicenseFile(path string) bool {
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return false
	}
	return parts[len(parts)-2] == "_licenses" && strings.HasSuffix(path, ".txt")
}

func isRulesFile(path string) bool {
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return false
	}
	return parts[len(parts)-2] == "_data" && filepath.Base(path) == "rules.yml"
}

func writeFile(path string, r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	return os.WriteFile(path, data, 0o644)
}

func readMeta(dir string) (*meta, error) {
	data, err := os.ReadFile(filepath.Join(dir, metaFile))
	if err != nil {
		return nil, err
	}
	var m meta
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func writeMeta(dir string) error {
	m := meta{FetchedAt: time.Now()}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, metaFile), data, 0o644)
}
