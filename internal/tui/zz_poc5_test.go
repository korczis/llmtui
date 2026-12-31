package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/patrikcze/llmtui/internal/history"
	"github.com/patrikcze/llmtui/internal/tools"
)

// A fenced call (no ID): run the check, break the code, run the same check.
func TestPOC45_RepeatedCheckNeverReruns(t *testing.T) {
	ws := t.TempDir()
	f := filepath.Join(ws, "code.txt")
	if err := os.WriteFile(f, []byte("good\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := newTestModel(t)
	m.adoptSession("s", history.Session{})
	c := tools.Call{Tool: tools.ToolRunCommand, Body: "grep -q good code.txt"}
	t.Logf("IsDurableSideEffect=%v", history.IsDurableSideEffect(c))
	runs := 0
	run := func() tools.Result {
		return executeDurableCall(c, operationGuard{log: m.operationLog, err: m.operationLogErr}, func() tools.Result {
			runs++
			return tools.NewRunner(ws, 64).Execute(c)
		})
	}
	if r := run(); r.Err != nil {
		t.Fatal(r.Err)
	}
	if err := os.WriteFile(f, []byte("broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	truth := tools.NewRunner(ws, 64).Execute(c)
	r := run()
	t.Logf("real result now: err=%v | reported: outcome=%v err=%v out=%q | executions=%d", truth.Err, r.Meta.Outcome, r.Err, r.Output, runs)
	if !history.IsDurableSideEffect(c) || runs != 1 || r.Err != nil || truth.Err == nil {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: the check fails now, yet the agent is told it succeeded")
}
