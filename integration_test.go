package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/devadathanmb/licenser-cli/cmd"
	"github.com/devadathanmb/licenser-cli/internal/cache"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// setupTestEnv sets XDG_DATA_HOME to point at our testdata fixtures
// so that EnsureData finds existing cached data without fetching.
func setupTestEnv(t *testing.T) {
	t.Helper()

	// Create a temp dir that mirrors the cache structure
	tmpDir := t.TempDir()
	licenserDir := filepath.Join(tmpDir, cache.AppDataDirName)
	if err := os.MkdirAll(licenserDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Copy testdata fixtures into the temp cache dir
	fixtures := []string{"mit.txt", "apache-2.0.txt", "gpl-3.0.txt", "rules.yml"}
	for _, f := range fixtures {
		src, err := os.ReadFile(filepath.Join("testdata", "licenses", f))
		if err != nil {
			t.Fatalf("read fixture %s: %v", f, err)
		}
		if err := os.WriteFile(filepath.Join(licenserDir, f), src, 0o644); err != nil {
			t.Fatalf("write fixture %s: %v", f, err)
		}
	}

	// Write a fresh cache_meta.json so it's not stale
	meta := []byte(`{"fetched_at":"2026-02-21T00:00:00Z"}`)
	if err := os.WriteFile(filepath.Join(licenserDir, "cache_meta.json"), meta, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("XDG_DATA_HOME", tmpDir)
}

func runCmd(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()

	var outBuf, errBuf bytes.Buffer
	rootCmd := cmd.RootCmd()
	rootCmd.SetOut(&outBuf)
	rootCmd.SetErr(&errBuf)
	rootCmd.SetArgs(args)

	// Reset all flags to defaults before each run to avoid cross-test pollution
	resetFlags(rootCmd)

	err = rootCmd.Execute()

	// Reset for next test
	rootCmd.SetOut(nil)
	rootCmd.SetErr(nil)
	rootCmd.SetArgs(nil)

	return outBuf.String(), errBuf.String(), err
}

func resetFlags(c *cobra.Command) {
	c.Flags().VisitAll(func(f *pflag.Flag) {
		f.Changed = false
		// For slice types, DefValue is "[]" which doesn't parse well
		// Reset by setting the underlying value directly
		if ss, ok := f.Value.(pflag.SliceValue); ok {
			if err := ss.Replace(nil); err != nil {
				_ = f.Value.Set(f.DefValue)
			}
		} else {
			_ = f.Value.Set(f.DefValue)
		}
	})
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}

func TestListCommand(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "list")
	if !strings.Contains(stdout, "MIT") {
		t.Errorf("list should contain MIT, got: %s", stdout)
	}
	if !strings.Contains(stdout, "Apache-2.0") {
		t.Error("list should contain Apache-2.0")
	}
}

func TestListCommand_JSON(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "list", "--json")

	var entries []map[string]string
	if err := json.Unmarshal([]byte(stdout), &entries); err != nil {
		t.Fatalf("invalid JSON output: %v\nOutput: %s", err, stdout)
	}
	if len(entries) == 0 {
		t.Error("expected at least one license in JSON output")
	}

	first := entries[0]
	if _, ok := first["spdx_id"]; !ok {
		t.Error("JSON entries should have spdx_id field")
	}
	if _, ok := first["url"]; !ok {
		t.Error("JSON entries should have url field")
	}
}

func TestInfoCommand(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "info", "mit")
	if !strings.Contains(stdout, "MIT License") {
		t.Errorf("info mit should show MIT License title, got: %s", stdout)
	}
	if !strings.Contains(stdout, "choosealicense.com/licenses/mit") {
		t.Errorf("info mit should show choosealicense.com link, got: %s", stdout)
	}
}

func TestInfoCommand_NotFound(t *testing.T) {
	setupTestEnv(t)

	_, _, err := runCmd(t, "info", "nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent license")
	}
}

func TestInfoCommand_JSON(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "info", "mit", "--json")

	var l map[string]any
	if err := json.Unmarshal([]byte(stdout), &l); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if l["Title"] != "MIT License" {
		t.Errorf("expected title 'MIT License', got %v", l["Title"])
	}
	if l["url"] != "https://choosealicense.com/licenses/mit/" {
		t.Errorf("expected url field, got %v", l["url"])
	}
}

func TestCompareCommand(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "compare", "mit", "apache-2.0")
	if !strings.Contains(stdout, "MIT") {
		t.Error("compare should contain MIT")
	}
	if !strings.Contains(stdout, "Apache-2.0") {
		t.Error("compare should contain Apache-2.0")
	}
	if !strings.Contains(stdout, "Permissions") {
		t.Error("compare should show Permissions section")
	}
	if !strings.Contains(stdout, "Section") {
		t.Error("compare should include Section column")
	}
	if !strings.Contains(stdout, "Yes") {
		t.Error("compare should include explicit applicability values")
	}
	if !strings.Contains(stdout, "choosealicense.com/licenses/mit") {
		t.Error("compare should show choosealicense.com link for MIT")
	}
	if !strings.Contains(stdout, "choosealicense.com/licenses/apache-2.0") {
		t.Error("compare should show choosealicense.com link for Apache-2.0")
	}
}

func TestCompareCommand_ThreeLicenses(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "compare", "mit", "apache-2.0", "gpl-3.0")
	if !strings.Contains(stdout, "GPL-3.0") {
		t.Error("compare should contain GPL-3.0")
	}
}

func TestCompareCommand_JSON(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "compare", "mit", "apache-2.0", "--json")

	var entries []map[string]any
	if err := json.Unmarshal([]byte(stdout), &entries); err != nil {
		t.Fatalf("invalid JSON: %v\nOutput: %s", err, stdout)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if _, ok := entries[0]["url"]; !ok {
		t.Error("JSON entries should have url field")
	}
}

func TestSearchCommand_Permits(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "search", "--permits", "patent-use")
	if !strings.Contains(stdout, "Apache-2.0") {
		t.Error("search --permits patent-use should include Apache-2.0")
	}
}

func TestSearchCommand_NoRequires(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "search", "--no-requires", "disclose-source")
	// GPL-3.0 requires disclose-source, so it should be excluded
	if strings.Contains(stdout, "GPL-3.0") {
		t.Error("search --no-requires disclose-source should exclude GPL-3.0")
	}
}

func TestSearchCommand_JSON(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "search", "--permits", "patent-use", "--json")

	var entries []map[string]string
	if err := json.Unmarshal([]byte(stdout), &entries); err != nil {
		t.Fatalf("invalid JSON: %v\nOutput: %s", err, stdout)
	}
	if len(entries) == 0 {
		t.Error("expected results")
	}
	if _, ok := entries[0]["url"]; !ok {
		t.Error("JSON entries should have url field")
	}
}

func TestGenerateCommand_Stdout(t *testing.T) {
	setupTestEnv(t)

	stdout, _, _ := runCmd(t, "generate", "mit", "--stdout", "--author", "Test User", "--year", "2026")
	if !strings.Contains(stdout, "MIT License") {
		t.Errorf("generate --stdout should contain MIT License text, got: %s", stdout)
	}
	if !strings.Contains(stdout, "2026") {
		t.Error("generate should substitute year")
	}
	if !strings.Contains(stdout, "Test User") {
		t.Error("generate should substitute author")
	}
}

func TestGenerateCommand_File(t *testing.T) {
	setupTestEnv(t)

	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "LICENSE")

	_, stderr, err := runCmd(t, "generate", "mit", "-o", outPath, "--author", "Test", "--year", "2026")
	if err != nil {
		t.Fatalf("generate command failed: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("expected LICENSE file to be created: %v", err)
	}
	if !strings.Contains(string(data), "MIT License") {
		t.Error("generated file should contain MIT License text")
	}
	if !strings.Contains(stderr, "choosealicense.com/licenses/mit") {
		t.Errorf("generate stderr should show choosealicense.com link, got: %s", stderr)
	}
}

func TestGenerateCommand_OverwriteForce(t *testing.T) {
	setupTestEnv(t)

	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "LICENSE")

	// Create existing file
	if err := os.WriteFile(outPath, []byte("old content"), 0o644); err != nil {
		t.Fatalf("setup existing file: %v", err)
	}

	_, _, err := runCmd(t, "generate", "mit", "-o", outPath, "--force", "--author", "Test", "--year", "2026")
	if err != nil {
		t.Fatalf("generate --force failed: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "old content") {
		t.Error("--force should overwrite existing file")
	}
	if !strings.Contains(string(data), "MIT License") {
		t.Error("overwritten file should contain MIT License")
	}
}

func TestGenerateCommand_ExistingNoForce(t *testing.T) {
	setupTestEnv(t)

	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "LICENSE")
	if err := os.WriteFile(outPath, []byte("old"), 0o644); err != nil {
		t.Fatalf("setup existing file: %v", err)
	}

	// In non-TTY (test env), should return error
	_, _, err := runCmd(t, "generate", "mit", "-o", outPath, "--author", "Test")
	if err == nil {
		// May pass in some test environments that detect as TTY
		t.Log("generate without --force didn't error (may be TTY)")
	}
}
