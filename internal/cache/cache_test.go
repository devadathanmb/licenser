package cache

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDataDir(t *testing.T) {
	// With XDG_DATA_HOME set
	t.Setenv("XDG_DATA_HOME", "/tmp/test-xdg")
	dir, err := DataDir()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("/tmp/test-xdg", AppDataDirName)
	if dir != want {
		t.Errorf("dir = %q, want %s", dir, want)
	}
}

func TestDataDir_Default(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	dir, err := DataDir()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dir == "" {
		t.Error("expected non-empty default dir")
	}
}

func TestIsStale_NoMeta(t *testing.T) {
	dir := t.TempDir()
	if !IsStale(dir) {
		t.Error("expected stale when no meta file exists")
	}
}

func TestIsStale_Fresh(t *testing.T) {
	dir := t.TempDir()
	m := meta{FetchedAt: time.Now()}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, metaFile), data, 0o644); err != nil {
		t.Fatalf("write meta file: %v", err)
	}

	if IsStale(dir) {
		t.Error("expected not stale when recently fetched")
	}
}

func TestIsStale_Old(t *testing.T) {
	dir := t.TempDir()
	m := meta{FetchedAt: time.Now().Add(-31 * 24 * time.Hour)}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, metaFile), data, 0o644); err != nil {
		t.Fatalf("write meta file: %v", err)
	}

	if !IsStale(dir) {
		t.Error("expected stale when fetched > 30 days ago")
	}
}

func TestFetchLicenses(t *testing.T) {
	tarball := buildTestTarball(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/gzip")
		if _, err := w.Write(tarball); err != nil {
			t.Fatalf("write response tarball: %v", err)
		}
	}))
	defer srv.Close()

	// Override the URL for testing
	origURL := tarballURL
	setTarballURL(srv.URL)
	defer setTarballURL(origURL)

	dir := t.TempDir()
	err := FetchLicenses(context.Background(), dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify license file was extracted
	if _, err := os.Stat(filepath.Join(dir, "mit.txt")); err != nil {
		t.Error("expected mit.txt to be extracted")
	}

	// Verify rules.yml was extracted
	if _, err := os.Stat(filepath.Join(dir, "rules.yml")); err != nil {
		t.Error("expected rules.yml to be extracted")
	}

	// Verify meta file was written
	if _, err := os.Stat(filepath.Join(dir, metaFile)); err != nil {
		t.Error("expected cache_meta.json to be written")
	}

	// Verify not stale
	if IsStale(dir) {
		t.Error("expected not stale after fresh fetch")
	}
}

func TestFetchLicenses_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	origURL := tarballURL
	setTarballURL(srv.URL)
	defer setTarballURL(origURL)

	dir := t.TempDir()
	err := FetchLicenses(context.Background(), dir)
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}

func TestEnsureData_UsesExistingFreshCache(t *testing.T) {
	dir := t.TempDir()

	// Set up a "fresh" cache
	if err := os.WriteFile(filepath.Join(dir, "mit.txt"), []byte("---\ntitle: MIT\n---\nbody"), 0o644); err != nil {
		t.Fatalf("write test license: %v", err)
	}
	m := meta{FetchedAt: time.Now()}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, metaFile), data, 0o644); err != nil {
		t.Fatalf("write meta file: %v", err)
	}

	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "xdg"))
	// Since XDG is set to a different path, EnsureData won't find the cache.
	// Instead, test hasData + IsStale directly.
	if !hasData(dir) {
		t.Error("expected hasData to be true")
	}
	if IsStale(dir) {
		t.Error("expected not stale")
	}
}

func TestLicenseCount(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mit.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "apache-2.0.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rules.yml"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	count := LicenseCount(dir)
	if count != 2 {
		t.Errorf("count = %d, want 2", count)
	}
}

func TestEnsureData_FreshCache(t *testing.T) {
	// Point XDG_DATA_HOME at a temp dir with pre-populated data
	tmpDir := t.TempDir()
	licenserDir := filepath.Join(tmpDir, AppDataDirName)
	if err := os.MkdirAll(licenserDir, 0o755); err != nil {
		t.Fatalf("create cache dir: %v", err)
	}

	if err := os.WriteFile(filepath.Join(licenserDir, "mit.txt"), []byte("---\ntitle: MIT\n---\nbody"), 0o644); err != nil {
		t.Fatalf("write test license: %v", err)
	}
	m := meta{FetchedAt: time.Now()}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(licenserDir, metaFile), data, 0o644); err != nil {
		t.Fatalf("write meta file: %v", err)
	}

	t.Setenv("XDG_DATA_HOME", tmpDir)

	dir, err := EnsureData(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dir != licenserDir {
		t.Errorf("dir = %q, want %q", dir, licenserDir)
	}
}

func TestEnsureData_StaleWithFetchFailure(t *testing.T) {
	// Pre-populate stale data, point to a bad URL → should fall back to stale data
	tmpDir := t.TempDir()
	licenserDir := filepath.Join(tmpDir, AppDataDirName)
	if err := os.MkdirAll(licenserDir, 0o755); err != nil {
		t.Fatalf("create cache dir: %v", err)
	}

	if err := os.WriteFile(filepath.Join(licenserDir, "mit.txt"), []byte("---\ntitle: MIT\n---\nbody"), 0o644); err != nil {
		t.Fatalf("write test license: %v", err)
	}
	m := meta{FetchedAt: time.Now().Add(-31 * 24 * time.Hour)}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(licenserDir, metaFile), data, 0o644); err != nil {
		t.Fatalf("write meta file: %v", err)
	}

	t.Setenv("XDG_DATA_HOME", tmpDir)

	// Point to a server that always fails
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	origURL := tarballURL
	setTarballURL(srv.URL)
	defer setTarballURL(origURL)

	dir, err := EnsureData(context.Background())
	if err != nil {
		t.Fatalf("expected fallback to stale data, got error: %v", err)
	}
	if dir != licenserDir {
		t.Errorf("dir = %q, want %q", dir, licenserDir)
	}
}

func TestEnsureData_NoCacheAndFetchFailure(t *testing.T) {
	// Empty cache dir, bad URL → should return error
	tmpDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmpDir)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	origURL := tarballURL
	setTarballURL(srv.URL)
	defer setTarballURL(origURL)

	_, err := EnsureData(context.Background())
	if err == nil {
		t.Fatal("expected error when no cache and fetch fails")
	}
}

func TestEnsureData_StaleTriggersRefresh(t *testing.T) {
	tmpDir := t.TempDir()
	licenserDir := filepath.Join(tmpDir, AppDataDirName)
	if err := os.MkdirAll(licenserDir, 0o755); err != nil {
		t.Fatalf("create cache dir: %v", err)
	}

	// Write stale meta + old data
	if err := os.WriteFile(filepath.Join(licenserDir, "old.txt"), []byte("---\ntitle: Old\n---\nold"), 0o644); err != nil {
		t.Fatalf("write old license: %v", err)
	}
	m := meta{FetchedAt: time.Now().Add(-31 * 24 * time.Hour)}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(licenserDir, metaFile), data, 0o644); err != nil {
		t.Fatalf("write stale meta file: %v", err)
	}

	t.Setenv("XDG_DATA_HOME", tmpDir)

	// Serve a fresh tarball
	tarball := buildTestTarball(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/gzip")
		if _, err := w.Write(tarball); err != nil {
			t.Fatalf("write response tarball: %v", err)
		}
	}))
	defer srv.Close()
	origURL := tarballURL
	setTarballURL(srv.URL)
	defer setTarballURL(origURL)

	dir, err := EnsureData(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should now have fresh meta
	if IsStale(dir) {
		t.Error("expected not stale after refresh")
	}

	// Should have new data
	if _, err := os.Stat(filepath.Join(dir, "mit.txt")); err != nil {
		t.Error("expected mit.txt after refresh")
	}
}

func TestHasData_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	if hasData(dir) {
		t.Error("expected no data in empty dir")
	}
}

func TestHasData_NonExistentDir(t *testing.T) {
	if hasData("/nonexistent/path/that/does/not/exist") {
		t.Error("expected no data for nonexistent dir")
	}
}

func TestHasData_OnlyNonTxtFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "rules.yml"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write rules file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, metaFile), []byte("x"), 0o644); err != nil {
		t.Fatalf("write meta file: %v", err)
	}
	if hasData(dir) {
		t.Error("expected no data when only non-.txt files exist")
	}
}

func TestLicenseCount_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	if count := LicenseCount(dir); count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestLicenseCount_NonExistentDir(t *testing.T) {
	if count := LicenseCount("/nonexistent"); count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestIsLicenseFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"github-abc123/_licenses/mit.txt", true},
		{"github-abc123/_licenses/apache-2.0.txt", true},
		{"github-abc123/_data/rules.yml", false},
		{"mit.txt", false},
		{"_licenses/mit.txt", true},
		{"github-abc123/_licenses/README.md", false},
	}
	for _, tt := range tests {
		if got := isLicenseFile(tt.path); got != tt.want {
			t.Errorf("isLicenseFile(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestIsRulesFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"github-abc123/_data/rules.yml", true},
		{"github-abc123/_licenses/mit.txt", false},
		{"rules.yml", false},
		{"_data/rules.yml", true},
		{"github-abc123/_data/other.yml", false},
	}
	for _, tt := range tests {
		if got := isRulesFile(tt.path); got != tt.want {
			t.Errorf("isRulesFile(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func buildTestTarball(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	// Add a license file
	licenseContent := []byte("---\ntitle: MIT License\nspdx-id: MIT\n---\nMIT License body")
	addTarFile(t, tw, "github-choosealicense-abc123/_licenses/mit.txt", licenseContent)

	// Add rules.yml
	rulesContent := []byte("permissions:\n- tag: commercial-use\n  label: Commercial use\n  description: May be used commercially\n")
	addTarFile(t, tw, "github-choosealicense-abc123/_data/rules.yml", rulesContent)

	if err := tw.Close(); err != nil {
		t.Fatalf("close tar writer: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("close gzip writer: %v", err)
	}
	return buf.Bytes()
}

func addTarFile(t *testing.T, tw *tar.Writer, name string, content []byte) {
	t.Helper()
	hdr := &tar.Header{
		Name: name,
		Mode: 0o644,
		Size: int64(len(content)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatal(err)
	}
}
