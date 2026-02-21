package context

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Info holds auto-detected context for license generation.
type Info struct {
	Author      string
	Email       string
	Year        string
	ProjectName string
}

// Detect resolves context from git config, environment variables, and defaults.
func Detect() Info {
	return Info{
		Author:      detectAuthor(),
		Email:       detectEmail(),
		Year:        strconv.Itoa(time.Now().Year()),
		ProjectName: detectProjectName(),
	}
}

// Detect author name
// Order: gitconfig.username -> $USER -> $USERNAME -> ""
func detectAuthor() string {
	if name := gitConfig("user.name"); name != "" {
		return name
	}
	if name := os.Getenv("USER"); name != "" {
		return name
	}
	if name := os.Getenv("USERNAME"); name != "" {
		return name
	}
	return ""
}

func detectEmail() string {
	return gitConfig("user.email")
}

func detectProjectName() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return filepath.Base(dir)
}

func gitConfig(key string) string {
	out, err := exec.Command("git", "config", "--get", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
