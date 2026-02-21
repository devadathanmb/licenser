package license

import (
	"strings"
	"testing"
)

func TestReplacePlaceholders(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		vars     map[string]string
		contains []string
		excludes []string
	}{
		{
			name:     "MIT style placeholders",
			body:     "Copyright (c) [year] [fullname]",
			vars:     map[string]string{"year": "2026", "fullname": "Jane Doe"},
			contains: []string{"2026", "Jane Doe"},
			excludes: []string{"[year]", "[fullname]"},
		},
		{
			name:     "Apache style placeholders",
			body:     "Copyright [yyyy] [name of copyright owner]",
			vars:     map[string]string{"year": "2026", "fullname": "Jane Doe"},
			contains: []string{"2026", "Jane Doe"},
			excludes: []string{"[yyyy]", "[name of copyright owner]"},
		},
		{
			name:     "email placeholder",
			body:     "Contact: [email]",
			vars:     map[string]string{"email": "jane@example.com"},
			contains: []string{"jane@example.com"},
			excludes: []string{"[email]"},
		},
		{
			name:     "project placeholder",
			body:     "[project] is licensed under...",
			vars:     map[string]string{"project": "myapp"},
			contains: []string{"myapp"},
			excludes: []string{"[project]"},
		},
		{
			name:     "empty vars leaves body unchanged",
			body:     "Copyright (c) [year] [fullname]",
			vars:     map[string]string{},
			contains: []string{"[year]", "[fullname]"},
		},
		{
			name:     "nil vars leaves body unchanged",
			body:     "Copyright (c) [year]",
			vars:     nil,
			contains: []string{"[year]"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ReplacePlaceholders(tt.body, tt.vars)
			for _, c := range tt.contains {
				if !strings.Contains(result, c) {
					t.Errorf("result should contain %q, got %q", c, result)
				}
			}
			for _, e := range tt.excludes {
				if strings.Contains(result, e) {
					t.Errorf("result should not contain %q, got %q", e, result)
				}
			}
		})
	}
}
