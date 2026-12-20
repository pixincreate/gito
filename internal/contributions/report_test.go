package contributions

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportUsesReviewDates(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	dir := filepath.Join(root, "org", "repo", "pr", "1")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	record := `{"kind":"pr","repo":"org/repo","number":1,"title":"Fix retries",
	"createdAt":"2024-11-01T00:00:00Z","attribution":"confirmed",
	"reviews":[{"id":"a","submittedAt":"2025-01-01T12:00:00Z"},{"id":"b","submittedAt":"2025-01-01T13:00:00Z"}],
	"evidence":[{"role":"authored"},{"role":"reviewed","id":"a"},{"role":"reviewed","id":"b"}]}`
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(record), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Report(root, out, "2025-01-01", "2025-01-01", nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"pr.reviewed": 1`) || !strings.Contains(string(data), `"submittedReviews": 2`) || strings.Contains(string(data), "authored") {
		t.Fatalf("unexpected counts: %s", data)
	}
}

func TestReportDoesNotCombineSnapshots(t *testing.T) {
	root := t.TempDir()
	for _, snapshot := range []string{"archive", "previous-20250101"} {
		dir := filepath.Join(root, snapshot)
		if err := os.MkdirAll(filepath.Join(dir, "org", "repo", "pr", "1"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "sources.json"), []byte(`[{"Name":"org/repo"}]`), 0600); err != nil {
			t.Fatal(err)
		}
		data := `{"kind":"pr","repo":"org/repo","number":1,"attribution":"confirmed","evidence":[{"role":"authored"}]}`
		if err := os.WriteFile(filepath.Join(dir, "org", "repo", "pr", "1", "data.json"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := Report(root, root, "", "", nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "summary.json"))
	if err != nil || !strings.Contains(string(data), `"pr.authored": 1`) {
		t.Fatalf("expected only the active snapshot: %s, %v", data, err)
	}
}
