package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/patrikcze/llmtui/internal/agent"
	"github.com/patrikcze/llmtui/internal/tools"
)

func TestPOC53_ReloadHidesBuildError(t *testing.T) {
	m := newTestModel(t)
	old := m.prov
	f := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(f, []byte("default_provider: x\nproviders:\n  x:\n    type: no-such-type\n    base_url: http://127.0.0.1:9\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.cfgPath = f
	m.input.SetValue("/config reload")
	m.runSlashCommand()
	t.Logf("notice=%q err=%q provider unchanged=%v", m.notice, m.errText, m.prov == old)
	if m.prov != old || m.errText != "" || !strings.Contains(m.notice, "reloaded") {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: an unusable provider is ignored and the reload is reported as a success")
}
func TestPOC54_SecondClarificationOverwritesFirst(t *testing.T) {
	r, err := agent.NewRun("r", "translate", agent.Limits{MaxCycles: 1, MaxToolCalls: 1, MaxTokens: 1, MaxElapsed: time.Minute, MaxRepeatedFailures: 1}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	r.SetContractInput("into French", time.Now())
	r.SetContractInput("formal tone", time.Now())
	if strings.Contains(r.ContractInput, "French") {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: only the last answer is kept: %q", r.ContractInput)
}
func TestPOC55_ExactBufferLine(t *testing.T) {
	d := t.TempDir()
	for _, n := range []int{32767, 32768} {
		if err := os.WriteFile(filepath.Join(d, "f"), []byte(strings.Repeat("x", n)), 0o644); err != nil {
			t.Fatal(err)
		}
		r := tools.NewRunner(d, 64).Execute(tools.Call{Tool: tools.ToolReadFile, Path: "f", Offset: 1, Limit: 1})
		t.Logf("%d bytes: err=%v", n, r.Err)
		if (n == 32768) != (r.Err != nil) {
			t.Fatal("NOT REPRODUCED")
		}
	}
	t.Log("PROVEN: a file of exactly 32768 bytes on one line cannot be read by range")
}
