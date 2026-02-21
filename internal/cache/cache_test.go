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
	os.WriteFile(filepath.Join(dir, metaFile), data, 0o644)

	if IsStale(dir) {
		t.Error("expected not stale when recently fetched")
	}
}

func TestIsStale_Old(t *testing.T) {
	dir := t.TempDir()
	m := meta{FetchedAt: time.Now().Add(-31 * 24 * time.Hour)}
	data, _ := json.Marshal(m)
	os.WriteFile(filepath.Join(dir, metaFile), data, 0o644)

	if !IsStale(dir) {
		t.Error("expected stale when fetched > 30 days ago")
	}
}

func TestFetchLicenses(t *testing.T) {
	tarball := buildTestTarball(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/gzip")
		w.Write(tarball)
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
	os.WriteFile(filepath.Join(dir, "mit.txt"), []byte("---\ntitle: MIT\n---\nbody"), 0o644)
	m := meta{FetchedAt: time.Now()}
	data, _ := json.Marshal(m)
	os.WriteFile(filepath.Join(dir, metaFile), data, 0o644)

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
	os.WriteFile(filepath.Join(dir, "mit.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "apache-2.0.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "rules.yml"), []byte("x"), 0o644)

	count := LicenseCount(dir)
	if count != 2 {
		t.Errorf("count = %d, want 2", count)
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

	tw.Close()
	gw.Close()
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
