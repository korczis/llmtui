package agent

import "testing"

func TestPOC49_CaseFoldedTarget(t *testing.T) {
	n := int64(1)
	if !ReadCoverageComplete("Notes.txt", []ReadObservation{{Target: "notes.txt", StartLine: 1, EndLine: 1, TotalLines: &n}}) {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: reading notes.txt satisfies a criterion for Notes.txt")
}
