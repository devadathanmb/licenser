package wizard

import "github.com/devadathanmb/licenser-cli/internal/license"

// Answers holds the user's responses to the wizard questions.
type Answers struct {
	Permissive bool
	Copyleft   bool
	PatentUse  bool
}

// Recommend returns licenses matching the user's answers.
// It always returns at least the featured licenses as a fallback.
func Recommend(store *license.Store, answers Answers) []license.License {
	var permits, requires, noRequires []string

	if answers.PatentUse {
		permits = append(permits, "patent-use")
	}

	if answers.Copyleft {
		requires = append(requires, "same-license")
	} else if answers.Permissive {
		// Permissive = no copyleft conditions
		noRequires = append(noRequires, "same-license", "same-license--file", "same-license--library")
	}

	results := store.Search(permits, requires, nil, noRequires)

	// Filter to only visible licenses
	var visible []license.License
	for _, l := range results {
		if !l.Hidden {
			visible = append(visible, l)
		}
	}

	if len(visible) == 0 {
		return store.FeaturedLicenses()
	}

	return visible
}
