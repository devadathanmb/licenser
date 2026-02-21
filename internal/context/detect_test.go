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

func TestDetectAuthor_FallbackToEnv(t *testing.T) {
	t.Setenv("USER", "testuser")
	// Can't easily mock git, but we can verify the function doesn't panic
	author := detectAuthor()
	if author == "" {
		t.Error("expected non-empty author from USER env var fallback")
	}
}
