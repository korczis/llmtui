package history

import (
	"testing"
	"time"

	"github.com/patrikcze/llmtui/internal/tools"
)

func TestPOC05_ResumeSkipsNewCall(t *testing.T) {
	d := t.TempDir()
	l, err := OpenOperationLog(d, "s")
	if err != nil {
		t.Fatal(err)
	}
	a := tools.Call{ID: "call_1", Tool: tools.ToolWriteFile, Path: "a.txt", Body: "A"}
	if _, err = l.Begin(a); err != nil {
		t.Fatal(err)
	}
	if err = l.Complete(a, true); err != nil {
		t.Fatal(err)
	}
	l2, err := OpenOperationLog(d, "s")
	if err != nil {
		t.Fatal(err)
	}
	dec, err := l2.Begin(tools.Call{ID: "call_1", Tool: tools.ToolWriteFile, Path: "OTHER.txt", Body: "B"})
	if err != nil || dec.State != OperationCompleted || !dec.Succeeded {
		t.Fatalf("NOT REPRODUCED %+v %v", dec, err)
	}
	t.Logf("PROVEN: a different write is reported as already completed: %+v", dec)
}
func TestPOC09_SessionNameCollision(t *testing.T) {
	n := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	a, b := NewSessionName(n), NewSessionName(n.Add(900*time.Millisecond))
	if a != b {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: both sessions are named %s", a)
}
