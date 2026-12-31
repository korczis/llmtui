package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/patrikcze/llmtui/internal/config"
	"github.com/patrikcze/llmtui/internal/history"
	"github.com/patrikcze/llmtui/internal/modelprofile"
	"github.com/patrikcze/llmtui/internal/provider"
	"github.com/patrikcze/llmtui/internal/tools"
)

func TestPOC45b_FencedCheckNeverReruns(t *testing.T) {
	ws := t.TempDir()
	f := filepath.Join(ws, "code.txt")
	if err := os.WriteFile(f, []byte("good\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := newTestModel(t)
	m.adoptSession("s", history.Session{})
	runs := 0
	step := func() tools.Result {
		calls := tools.Parse("```tool run_command\ngrep -q good code.txt\n```")
		if len(calls) != 1 || calls[0].ID != "" {
			t.Fatalf("setup: %+v", calls)
		}
		return executeDurableCall(calls[0], operationGuard{log: m.operationLog, err: m.operationLogErr}, func() tools.Result {
			runs++
			return tools.NewRunner(ws, 64).Execute(calls[0])
		})
	}
	if r := step(); r.Err != nil {
		t.Fatal(r.Err)
	}
	if err := os.WriteFile(f, []byte("broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	truth := tools.NewRunner(ws, 64).Execute(tools.Call{Tool: tools.ToolRunCommand, Body: "grep -q good code.txt"})
	r := step()
	if runs != 1 || r.Err != nil || truth.Err == nil {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: parsed from a fenced reply; really fails now (%v), reported outcome=%v %q, executions=%d", truth.Err, r.Meta.Outcome, r.Output, runs)
}
func TestPOC63_CtrlLKeepsSummary(t *testing.T) {
	m := newTestModel(t)
	m.summary = "OLD CONVERSATION"
	m.session.Messages = append(m.session.Messages, provider.Message{Role: provider.RoleUser, Content: "OLD MESSAGE"})
	m.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	_, sum, _ := m.requestHistory()
	t.Logf("messages left=%d summary=%q", len(m.session.Messages), sum)
	if len(m.session.Messages) != 1 || m.session.Messages[0].Role != provider.RoleSystem || sum != "OLD CONVERSATION" {
		t.Fatalf("NOT REPRODUCED %q", sum)
	}
	m.input.SetValue("/history clear")
	m.runSlashCommand()
	t.Logf("PROVEN: after ctrl+l only the system prompt is left, but the next request still gets summary %q; /history clear leaves %q", sum, m.summary)
}
func TestPOC64_QueueSurvivesLoad(t *testing.T) {
	m := newTestModel(t)
	m.historyDir = t.TempDir()
	if _, err := history.Save(m.historyDir, "other", history.Session{Model: "x"}); err != nil {
		t.Fatal(err)
	}
	m.queue.items = []queuedMessage{{text: "meant for the first chat"}}
	m.queue.paused = true
	m.input.SetValue("/history load other")
	m.runSlashCommand()
	if m.sessionName != "other" || len(m.queue.items) != 1 {
		t.Fatalf("NOT REPRODUCED %q %v %q", m.sessionName, m.queue.items, m.errText)
	}
	t.Logf("PROVEN: chat %q now holds the queued message %q", m.sessionName, m.queue.items[0].text)
}
func TestPOC65_RetrySendsToolResults(t *testing.T) {
	m := newTestModel(t)
	m.dispatch("What is in main.go?", nil)
	m.dispatch(tools.ResultsPrefix+" read_file main.go: package main", nil)
	if !strings.HasPrefix(m.lastUserMsg, tools.ResultsPrefix) {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: /retry would send %q", m.lastUserMsg)
}
func TestPOC66_UsageDropsPartOfFirstDay(t *testing.T) {
	now := time.Date(2026, 1, 10, 18, 0, 0, 0, time.UTC)
	s := usageRangeLast7.since(now)
	if s.Hour() != 18 {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: at 18:00 the 7-day range starts %s, so that day's first 18 hours are missing", s.Format("2006-01-02 15:04"))
}

func TestPOC67_ProfileChoiceIsRandom(t *testing.T) {
	m := newTestModel(t)
	m.cfg.ModelProfiles = map[string]config.ModelProfileConfig{
		"a": {Match: []string{"qwen"}, ContextWindow: 1000},
		"b": {Match: []string{"qwen"}, ContextWindow: 2000},
	}
	seen := map[string]int{}
	for i := 0; i < 60; i++ {
		m.rebuildFromConfig()
		p, _ := modelprofile.Match(m.profiles, "qwen3")
		seen[p.Name]++
	}
	if len(seen) != 2 {
		t.Fatalf("NOT REPRODUCED %v", seen)
	}
	t.Logf("PROVEN: same config, 60 rebuilds, profile chosen: %v", seen)
}
