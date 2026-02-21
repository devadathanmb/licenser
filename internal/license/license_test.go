package license

import (
	"os"
	"testing"
)

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../testdata/licenses/" + name)
	if err != nil {
		t.Fatalf("read testdata %s: %v", name, err)
	}
	return data
}

func TestParseLicense_MIT(t *testing.T) {
	data := readTestdata(t, "mit.txt")
	l, err := ParseLicense("mit", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if l.Title != "MIT License" {
		t.Errorf("title = %q, want %q", l.Title, "MIT License")
	}
	if l.SPDXID != "MIT" {
		t.Errorf("spdx-id = %q, want %q", l.SPDXID, "MIT")
	}
	if !l.Featured {
		t.Error("expected featured to be true")
	}
	if l.Hidden {
		t.Error("expected hidden to be false")
	}
	if l.Filename != "mit" {
		t.Errorf("filename = %q, want %q", l.Filename, "mit")
	}
	if len(l.Permissions) != 4 {
		t.Errorf("permissions count = %d, want 4", len(l.Permissions))
	}
	if len(l.Conditions) != 1 {
		t.Errorf("conditions count = %d, want 1", len(l.Conditions))
	}
	if len(l.Limitations) != 2 {
		t.Errorf("limitations count = %d, want 2", len(l.Limitations))
	}
	if l.Body == "" {
		t.Error("body should not be empty")
	}
	if l.Body[:11] != "MIT License" {
		t.Errorf("body should start with 'MIT License', got %q", l.Body[:20])
	}
}

func TestParseLicense_Apache(t *testing.T) {
	data := readTestdata(t, "apache-2.0.txt")
	l, err := ParseLicense("apache-2.0", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if l.SPDXID != "Apache-2.0" {
		t.Errorf("spdx-id = %q, want %q", l.SPDXID, "Apache-2.0")
	}
	if l.Note == "" {
		t.Error("apache-2.0 should have a note")
	}
	if len(l.Using) == 0 {
		t.Error("expected using projects")
	}
}

func TestParseLicense_GPL(t *testing.T) {
	data := readTestdata(t, "gpl-3.0.txt")
	l, err := ParseLicense("gpl-3.0", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if l.SPDXID != "GPL-3.0" {
		t.Errorf("spdx-id = %q, want %q", l.SPDXID, "GPL-3.0")
	}
}

func TestLicenseURL(t *testing.T) {
	l := &License{Filename: "mit"}
	want := "https://choosealicense.com/licenses/mit/"
	if got := l.URL(); got != want {
		t.Errorf("URL() = %q, want %q", got, want)
	}

	l2 := &License{Filename: "apache-2.0"}
	want2 := "https://choosealicense.com/licenses/apache-2.0/"
	if got := l2.URL(); got != want2 {
		t.Errorf("URL() = %q, want %q", got, want2)
	}
}

func TestParseLicense_MissingFrontMatter(t *testing.T) {
	_, err := ParseLicense("bad", []byte("no front matter here"))
	if err == nil {
		t.Fatal("expected error for missing front matter")
	}
}

func TestParseLicense_MalformedYAML(t *testing.T) {
	data := []byte("---\ntitle: [invalid\n---\nbody")
	_, err := ParseLicense("bad", data)
	if err == nil {
		t.Fatal("expected error for malformed YAML")
	}
}

func TestParseRules(t *testing.T) {
	data := readTestdata(t, "rules.yml")
	r, err := ParseRules(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(r.Permissions) == 0 {
		t.Error("expected permissions rules")
	}
	if len(r.Conditions) == 0 {
		t.Error("expected conditions rules")
	}
	if len(r.Limitations) == 0 {
		t.Error("expected limitations rules")
	}

	// Verify a known tag exists
	found := false
	for _, p := range r.Permissions {
		if p.Tag == "commercial-use" {
			found = true
			if p.Label == "" {
				t.Error("commercial-use should have a label")
			}
			break
		}
	}
	if !found {
		t.Error("expected commercial-use in permissions")
	}
}
