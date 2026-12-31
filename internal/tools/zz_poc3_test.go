package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPOC50_UnreadableDirExhaustiveZero(t *testing.T) {
	d := t.TempDir()
	s := filepath.Join(d, "locked")
	if err := os.Mkdir(s, 0o755); err != nil {
		t.Fatal(err)
	}
	pocW(t, s, "a.txt", "needle\n", 0o644)
	pocW(t, d, "b.txt", "hay\n", 0o644)
	if err := os.Chmod(s, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(s, 0o755) })
	r := r0(d).Execute(Call{Tool: ToolGrep, Path: ".", Body: "needle"})
	t.Logf("out=%q outcome=%v complete=%v skipped=%v totalKnown=%v", r.Output, r.Meta.Outcome, r.Meta.Coverage.SourceComplete, r.Meta.Search.Skipped, r.Meta.Search.MatchesTotal != nil)
	if !r.Meta.Coverage.SourceComplete || r.Meta.Search.MatchesTotal == nil {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: unreadable directory, yet the zero is reported as exhaustive")
}
