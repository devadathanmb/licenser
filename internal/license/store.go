package license

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// Store holds parsed licenses and rules.
type Store struct {
	Licenses []License
	Rules    Rules
}

// LoadFromFS walks an fs.FS, parsing all .txt license files and rules.yml.
func LoadFromFS(fsys fs.FS) (*Store, error) {
	s := &Store{}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read license dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()

		if name == "rules.yml" {
			data, err := fs.ReadFile(fsys, name)
			if err != nil {
				return nil, fmt.Errorf("read rules.yml: %w", err)
			}
			rules, err := ParseRules(data)
			if err != nil {
				return nil, err
			}
			s.Rules = *rules
			continue
		}

		if filepath.Ext(name) != ".txt" {
			continue
		}

		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}

		base := strings.TrimSuffix(name, ".txt")
		l, err := ParseLicense(base, data)
		if err != nil {
			return nil, err
		}
		s.Licenses = append(s.Licenses, *l)
	}

	return s, nil
}

// FindLicense returns the first license matching query by SPDX ID, filename, or title (case-insensitive).
// Returns nil if no match is found.
func (s *Store) FindLicense(query string) *License {
	q := strings.ToLower(query)
	for i := range s.Licenses {
		l := &s.Licenses[i]
		if strings.EqualFold(l.SPDXID, q) ||
			strings.EqualFold(l.Filename, q) ||
			strings.EqualFold(l.Title, q) {
			return l
		}
	}
	return nil
}

// VisibleLicenses returns all licenses where Hidden is false.
// These are licenses notable or popular enough to display in UI lists.
func (s *Store) VisibleLicenses() []License {
	var out []License
	for _, l := range s.Licenses {
		if !l.Hidden {
			out = append(out, l)
		}
	}
	return out
}

// FeaturedLicenses returns all licenses where Featured is true.
// Featured licenses are highlighted prominently (e.g., on the home page).
func (s *Store) FeaturedLicenses() []License {
	var out []License
	for _, l := range s.Licenses {
		if l.Featured {
			out = append(out, l)
		}
	}
	return out
}

// Search filters licenses by rule tags, returning only visible (non-hidden) licenses.
// A license matches if it has all specified permits, requires, and forbids tags,
// and none of the noRequires tags. Used by the recommendation engine to filter
// based on user preferences (e.g., patent protection, copyleft conditions).
func (s *Store) Search(permits, requires, forbids, noRequires []string) []License {
	var out []License
	for _, l := range s.Licenses {
		if l.Hidden {
			continue // Skip hidden licenses
		}
		if !containsAll(l.Permissions, permits) {
			continue
		}
		if !containsAll(l.Conditions, requires) {
			continue
		}
		if !containsAll(l.Limitations, forbids) {
			continue
		}
		if containsAny(l.Conditions, noRequires) {
			continue
		}
		out = append(out, l)
	}
	return out
}

func containsAll(haystack, needles []string) bool {
	set := make(map[string]struct{}, len(haystack))
	for _, h := range haystack {
		set[h] = struct{}{}
	}
	for _, n := range needles {
		if _, ok := set[n]; !ok {
			return false
		}
	}
	return true
}

func containsAny(haystack, needles []string) bool {
	set := make(map[string]struct{}, len(haystack))
	for _, h := range haystack {
		set[h] = struct{}{}
	}
	for _, n := range needles {
		if _, ok := set[n]; ok {
			return true
		}
	}
	return false
}
