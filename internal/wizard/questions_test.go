package wizard

import (
	"os"
	"testing"

	"github.com/devadathanmb/licenser-cli/internal/license"
)

func loadTestStore(t *testing.T) *license.Store {
	t.Helper()
	s, err := license.LoadFromFS(os.DirFS("../../testdata/licenses"))
	if err != nil {
		t.Fatalf("load test store: %v", err)
	}
	return s
}

func TestRecommend_Permissive(t *testing.T) {
	store := loadTestStore(t)
	results := Recommend(store, Answers{Permissive: true})

	if len(results) == 0 {
		t.Fatal("expected at least one result for permissive")
	}

	// MIT should be in the results (permissive, no copyleft)
	found := false
	for _, l := range results {
		if l.SPDXID == "MIT" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected MIT in permissive results")
	}

	// GPL should NOT be in the results (it has same-license condition)
	for _, l := range results {
		if l.SPDXID == "GPL-3.0" {
			t.Error("GPL-3.0 should not be in permissive results")
		}
	}
}

func TestRecommend_Copyleft(t *testing.T) {
	store := loadTestStore(t)
	results := Recommend(store, Answers{Copyleft: true})

	if len(results) == 0 {
		t.Fatal("expected at least one result for copyleft")
	}

	// GPL should be in the results
	found := false
	for _, l := range results {
		if l.SPDXID == "GPL-3.0" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected GPL-3.0 in copyleft results")
	}
}

func TestRecommend_PatentUse(t *testing.T) {
	store := loadTestStore(t)
	results := Recommend(store, Answers{PatentUse: true})

	if len(results) == 0 {
		t.Fatal("expected at least one result for patent-use")
	}

	// All results should have patent-use permission
	for _, l := range results {
		found := false
		for _, p := range l.Permissions {
			if p == "patent-use" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s should have patent-use permission", l.SPDXID)
		}
	}
}

func TestRecommend_PermissiveAndPatent(t *testing.T) {
	store := loadTestStore(t)
	results := Recommend(store, Answers{Permissive: true, PatentUse: true})

	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}

	// Apache-2.0 should match (permissive + patent-use)
	found := false
	for _, l := range results {
		if l.SPDXID == "Apache-2.0" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected Apache-2.0 in permissive+patent results")
	}
}

func TestRecommend_NoPreferences(t *testing.T) {
	store := loadTestStore(t)
	results := Recommend(store, Answers{})

	// With no filters, should return all visible licenses
	if len(results) == 0 {
		t.Fatal("expected results even with no preferences")
	}
}
