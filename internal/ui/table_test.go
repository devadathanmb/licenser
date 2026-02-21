package ui

import (
	"os"
	"strings"
	"testing"

	"github.com/devadathanmb/licenser-cli/internal/license"
)

func loadTestStore(t *testing.T) *license.Store {
	t.Helper()
	s, err := license.LoadFromFS(os.DirFS("../../testdata/licenses"))
	if err != nil {
		t.Fatalf("load test store: %v", err)
	}
	return s
}

func TestRenderComparisonTable(t *testing.T) {
	store := loadTestStore(t)

	mit := store.FindLicense("MIT")
	apache := store.FindLicense("Apache-2.0")
	if mit == nil || apache == nil {
		t.Fatal("expected to find MIT and Apache-2.0 licenses")
	}

	result := RenderComparisonTable([]license.License{*mit, *apache}, store.Rules)

	if result == "" {
		t.Fatal("expected non-empty table output")
	}

	// Should contain license names
	if !strings.Contains(result, "MIT") {
		t.Error("table should contain MIT")
	}
	if !strings.Contains(result, "Apache-2.0") {
		t.Error("table should contain Apache-2.0")
	}

	// Should contain section headers
	if !strings.Contains(result, "Permissions") {
		t.Error("table should contain Permissions section")
	}
	if !strings.Contains(result, "Conditions") {
		t.Error("table should contain Conditions section")
	}
	if !strings.Contains(result, "Limitations") {
		t.Error("table should contain Limitations section")
	}

	// Should contain hierarchy headers and explicit applicability values.
	if !strings.Contains(result, "Section") {
		t.Error("table should contain Section header")
	}
	if !strings.Contains(result, "Rule") {
		t.Error("table should contain Rule header")
	}
	if !strings.Contains(result, "Yes") {
		t.Error("table should contain explicit applicability values")
	}
}

func TestRenderComparisonTable_ThreeLicenses(t *testing.T) {
	store := loadTestStore(t)

	mit := store.FindLicense("MIT")
	apache := store.FindLicense("Apache-2.0")
	gpl := store.FindLicense("GPL-3.0")
	if mit == nil || apache == nil || gpl == nil {
		t.Fatal("expected to find all three licenses")
	}

	result := RenderComparisonTable([]license.License{*mit, *apache, *gpl}, store.Rules)

	if !strings.Contains(result, "GPL-3.0") {
		t.Error("table should contain GPL-3.0")
	}
}
