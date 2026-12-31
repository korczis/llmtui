package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/patrikcze/llmtui/internal/history"
	"github.com/patrikcze/llmtui/internal/provider"
	"github.com/patrikcze/llmtui/internal/tools"
)

// Two processes: the first writes a.txt, the second resumes the session and
// writes b.txt. The backend sends no tool-call IDs, as Ollama may.
func TestPOC05_ResumeEndToEnd(t *testing.T) {
	ws, hist := t.TempDir(), t.TempDir()
	run := func(m *Model, path string) tools.Result {
		tcs := []provider.ToolCall{{Name: tools.ToolWriteFile, Arguments: `{"path":"` + path + `","content":"hello"}`}}
		tools.EnsureToolCallIDs(tcs, &m.toolCallSeq)
		c := tools.CallsFromNative(tcs)[0]
		return executeDurableCall(c, operationGuard{log: m.operationLog, err: m.operationLogErr}, func() tools.Result {
			return tools.NewRunner(ws, 64).Execute(c)
		})
	}
	m1 := newTestModel(t)
	m1.cfg.Chat.HistoryDir = hist
	m1.adoptSession("s", history.Session{})
	if r := run(m1, "a.txt"); r.Err != nil {
		t.Fatal(r.Err)
	}
	m2 := newTestModel(t)
	m2.cfg.Chat.HistoryDir = hist
	m2.adoptSession("s", history.Session{})
	r := run(m2, "b.txt")
	_, statErr := os.Stat(filepath.Join(ws, "b.txt"))
	if statErr == nil || r.Err != nil {
		t.Fatalf("NOT REPRODUCED stat=%v err=%v", statErr, r.Err)
	}
	t.Logf("PROVEN: b.txt missing, yet Outcome=%v Output=%q", r.Meta.Outcome, r.Output)
}
func TestPOC20_RagIndexSynchronous(t *testing.T) {
	m := newTestModel(t)
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "a.md"), []byte("# hello\nworld\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m.cfg.RAG.Workspace.MaxFileKB, m.cfg.RAG.Workspace.MaxTotalMB = 100, 10
	m.toolRunner = tools.NewRunner(d, 64)
	cmd := m.ragIndexCmd()
	if m.ragIndex == nil || cmd != nil {
		t.Fatalf("NOT REPRODUCED idx=%v err=%q", m.ragIndex, m.errText)
	}
	t.Logf("PROVEN: index built inside the call, returned cmd=nil; root=%s", m.ragRoot)
}
