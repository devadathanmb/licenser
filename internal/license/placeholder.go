package license

import "strings"

// ReplacePlaceholders substitutes template placeholders in a license body.
// Supported keys in vars: "year", "fullname", "email", "project".
func ReplacePlaceholders(body string, vars map[string]string) string {
	var oldNew []string

	if v, ok := vars["year"]; ok && v != "" {
		oldNew = append(oldNew, "[year]", v, "[yyyy]", v)
	}
	if v, ok := vars["fullname"]; ok && v != "" {
		oldNew = append(oldNew, "[fullname]", v, "[name of copyright owner]", v)
	}
	if v, ok := vars["email"]; ok && v != "" {
		oldNew = append(oldNew, "[email]", v)
	}
	if v, ok := vars["project"]; ok && v != "" {
		oldNew = append(oldNew, "[project]", v, "[description]", v)
	}

	if len(oldNew) == 0 {
		return body
	}
	return strings.NewReplacer(oldNew...).Replace(body)
}
