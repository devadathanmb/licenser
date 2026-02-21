package license

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// License represents a software license parsed from a choosealicense.com .txt file.
// Featured licenses are highlighted in recommendations. Hidden licenses are included
// for completeness but not shown in UI lists (e.g., niche or deprecated licenses).
// See: https://github.com/github/choosealicense.com#optional-fields
type License struct {
	Title       string            `yaml:"title"`
	SPDXID      string            `yaml:"spdx-id"`
	Featured    bool              `yaml:"featured"` // Shown prominently on home page
	Hidden      bool              `yaml:"hidden"`   // Excluded from UI lists and recommendations (default: true)
	Description string            `yaml:"description"`
	How         string            `yaml:"how"`
	Note        string            `yaml:"note,omitempty"`
	Nickname    string            `yaml:"nickname,omitempty"`
	Using       map[string]string `yaml:"using"`
	Permissions []string          `yaml:"permissions"`
	Conditions  []string          `yaml:"conditions"`
	Limitations []string          `yaml:"limitations"`
	Body        string            `yaml:"-"`
	Filename    string            `yaml:"-"`
}

// Rule describes a single permission, condition, or limitation tag.
type Rule struct {
	Tag         string `yaml:"tag"`
	Label       string `yaml:"label"`
	Description string `yaml:"description"`
}

// Rules holds the full taxonomy of permissions, conditions, and limitations.
type Rules struct {
	Permissions []Rule `yaml:"permissions"`
	Conditions  []Rule `yaml:"conditions"`
	Limitations []Rule `yaml:"limitations"`
}

const choosealicenseBaseURL = "https://choosealicense.com/licenses/"

// URL returns the choosealicense.com page URL for this license.
func (l *License) URL() string {
	return choosealicenseBaseURL + l.Filename + "/"
}

var yamlSeparator = []byte("---")

// ParseLicense parses a choosealicense.com .txt file into a License.
// The filename parameter is the base name without extension (e.g. "mit").
func ParseLicense(filename string, data []byte) (*License, error) {
	front, body, err := splitFrontMatter(data)
	if err != nil {
		return nil, fmt.Errorf("parse license %s: %w", filename, err)
	}

	var l License
	if err := yaml.Unmarshal(front, &l); err != nil {
		return nil, fmt.Errorf("parse license %s: unmarshal YAML: %w", filename, err)
	}

	l.Body = body
	l.Filename = filename
	return &l, nil
}

// ParseRules parses a rules.yml file into the Rules taxonomy.
func ParseRules(data []byte) (*Rules, error) {
	var r Rules
	if err := yaml.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse rules: %w", err)
	}
	return &r, nil
}

// splitFrontMatter splits YAML front matter from the body.
// Expects data in the form: ---\n<yaml>\n---\n<body>
func splitFrontMatter(data []byte) (front []byte, body string, err error) {
	data = bytes.TrimSpace(data)
	if !bytes.HasPrefix(data, yamlSeparator) {
		return nil, "", fmt.Errorf("missing opening YAML front matter delimiter")
	}

	// Skip past the opening ---
	data = data[len(yamlSeparator):]

	// Find the closing ---
	idx := bytes.Index(data, yamlSeparator)
	if idx < 0 {
		return nil, "", fmt.Errorf("missing closing YAML front matter delimiter")
	}

	front = bytes.TrimSpace(data[:idx])
	body = strings.TrimSpace(string(data[idx+len(yamlSeparator):]))
	return front, body, nil
}
