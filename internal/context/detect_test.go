package context

import (
	"strconv"
	"testing"
	"time"
)

func TestDetect_Year(t *testing.T) {
	info := Detect()
	want := strconv.Itoa(time.Now().Year())
	if info.Year != want {
		t.Errorf("year = %q, want %q", info.Year, want)
	}
}

func TestDetect_Project(t *testing.T) {
	info := Detect()
	// We're running from the context package dir, so project should be "context"
	if info.ProjectName == "" {
		t.Error("expected non-empty project name")
	}
}

func TestDetect_Author(t *testing.T) {
	info := Detect()
	// In a dev environment, at least one of git config or USER should be set
	if info.Author == "" {
		t.Skip("no git user.name or USER env var set")
	}
}

func TestDetect_Email(t *testing.T) {
	info := Detect()
	// Email may or may not be set depending on environment
	_ = info.Email
}

func TestDetectAuthor_FallbackToUSER(t *testing.T) {
	t.Setenv("USER", "testuser")
	author := detectAuthor()
	if author == "" {
		t.Error("expected non-empty author from USER env var fallback")
	}
}

func TestDetectAuthor_FallbackToUSERNAME(t *testing.T) {
	// Unset USER to force USERNAME fallback
	t.Setenv("USER", "")
	t.Setenv("USERNAME", "winuser")
	// Set GIT_CONFIG_NOSYSTEM and HOME to prevent git config from returning a value
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("HOME", t.TempDir())
	author := detectAuthor()
	if author != "winuser" {
		t.Errorf("expected 'winuser' from USERNAME fallback, got %q", author)
	}
}

func TestDetectAuthor_NoSourceReturnsEmpty(t *testing.T) {
	t.Setenv("USER", "")
	t.Setenv("USERNAME", "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("HOME", t.TempDir())
	author := detectAuthor()
	if author != "" {
		t.Errorf("expected empty author when no sources available, got %q", author)
	}
}

func TestDetectEmail(t *testing.T) {
	// detectEmail just calls gitConfig("user.email") — verify it doesn't panic
	email := detectEmail()
	_ = email // may or may not be set
}

func TestDetectProjectName(t *testing.T) {
	name := detectProjectName()
	if name == "" {
		t.Error("expected non-empty project name from cwd")
	}
	// Should be the basename of the current directory
	if name == "/" || name == "." {
		t.Errorf("unexpected project name %q", name)
	}
}

func TestGitConfig_InvalidKey(t *testing.T) {
	// An invalid git config key should return empty, not panic
	result := gitConfig("nonexistent.key.that.does.not.exist")
	if result != "" {
		t.Errorf("expected empty for nonexistent git config key, got %q", result)
	}
}
