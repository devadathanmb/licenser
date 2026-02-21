package license

import (
	"os"
	"testing"
	"testing/fstest"
)

func testMapFS(t *testing.T) fstest.MapFS {
	t.Helper()
	mit := readTestdata(t, "mit.txt")
	apache := readTestdata(t, "apache-2.0.txt")
	gpl := readTestdata(t, "gpl-3.0.txt")
	rules := readTestdata(t, "rules.yml")

	return fstest.MapFS{
		"mit.txt":        {Data: mit},
		"apache-2.0.txt": {Data: apache},
		"gpl-3.0.txt":    {Data: gpl},
		"rules.yml":      {Data: rules},
	}
}

func TestLoadFromFS(t *testing.T) {
	s, err := LoadFromFS(testMapFS(t))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(s.Licenses) != 3 {
		t.Errorf("license count = %d, want 3", len(s.Licenses))
	}
	if len(s.Rules.Permissions) == 0 {
		t.Error("expected rules to be loaded")
	}
}

func TestLoadFromFS_RealDir(t *testing.T) {
	s, err := LoadFromFS(os.DirFS("../../testdata/licenses"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.Licenses) != 3 {
		t.Errorf("license count = %d, want 3", len(s.Licenses))
	}
}

func TestFindLicense(t *testing.T) {
	s, err := LoadFromFS(testMapFS(t))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		query string
		want  string
	}{
		{"MIT", "MIT"},
		{"mit", "MIT"},
		{"Apache-2.0", "Apache-2.0"},
		{"apache-2.0", "Apache-2.0"},
		{"MIT License", "MIT"},
		{"gpl-3.0", "GPL-3.0"},
		{"nonexistent", ""},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			l := s.FindLicense(tt.query)
			if tt.want == "" {
				if l != nil {
					t.Errorf("expected nil, got %q", l.SPDXID)
				}
				return
			}
			if l == nil {
				t.Fatalf("expected license, got nil")
			}
			if l.SPDXID != tt.want {
				t.Errorf("spdx-id = %q, want %q", l.SPDXID, tt.want)
			}
		})
	}
}

func TestVisibleLicenses(t *testing.T) {
	s, err := LoadFromFS(testMapFS(t))
	if err != nil {
		t.Fatal(err)
	}

	visible := s.VisibleLicenses()
	if len(visible) != 3 {
		t.Errorf("visible count = %d, want 3 (none are hidden)", len(visible))
	}
}

func TestFeaturedLicenses(t *testing.T) {
	s, err := LoadFromFS(testMapFS(t))
	if err != nil {
		t.Fatal(err)
	}

	featured := s.FeaturedLicenses()
	for _, l := range featured {
		if !l.Featured {
			t.Errorf("%s is not featured but was returned", l.SPDXID)
		}
	}
	if len(featured) == 0 {
		t.Error("expected at least one featured license")
	}
}

func TestSearch(t *testing.T) {
	s, err := LoadFromFS(testMapFS(t))
	if err != nil {
		t.Fatal(err)
	}

	// Search for licenses that permit patent-use
	results := s.Search([]string{"patent-use"}, nil, nil, nil)
	for _, l := range results {
		found := false
		for _, p := range l.Permissions {
			if p == "patent-use" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s does not have patent-use permission", l.SPDXID)
		}
	}

	// Search with no-requires: should exclude licenses with that condition
	all := s.Search(nil, nil, nil, nil)
	filtered := s.Search(nil, nil, nil, []string{"disclose-source"})
	if len(filtered) >= len(all) && len(all) > 0 {
		// Filtered should have fewer or equal results
		// (GPL requires disclose-source, so it should be excluded)
		hasGPL := false
		for _, l := range filtered {
			if l.SPDXID == "GPL-3.0" {
				hasGPL = true
			}
		}
		if hasGPL {
			t.Error("GPL-3.0 should be excluded by --no-requires disclose-source")
		}
	}
}
