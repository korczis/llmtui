package history

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/patrikcze/llmtui/internal/tools"
)

func TestPOC27b_SecondSaveErasesFirst(t *testing.T) {
	d, n := t.TempDir(), time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	var p string
	for i, model := range []string{"first-chat", "second-chat"} {
		var err error
		p, err = Save(d, NewSessionName(n.Add(time.Duration(i)*900*time.Millisecond)), Session{Model: model})
		if err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(p)
	f, _ := filepath.Glob(filepath.Join(d, "*.json"))
	if len(f) != 1 || strings.Contains(string(b), "first-chat") {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: two chats saved, %d file left, the first chat is gone", len(f))
}
func TestPOC57_TornJournalLine(t *testing.T) {
	d := t.TempDir()
	l, err := OpenOperationLog(d, "s")
	if err != nil {
		t.Fatal(err)
	}
	c := tools.Call{ID: "call_1", Tool: tools.ToolWriteFile, Path: "a", Body: "A"}
	if _, err = l.Begin(c); err != nil {
		t.Fatal(err)
	}
	if err = l.Complete(c, true); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(l.path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Truncate(l.path, fi.Size()-10); err != nil {
		t.Fatal(err)
	}
	if _, err = OpenOperationLog(d, "s"); err == nil {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: a half-written last line makes the journal unusable: %v", err)
}
