package tui

import (
	"testing"
	"time"

	"github.com/patrikcze/llmtui/internal/provider"
)

func TestPOC25_ClarificationDropsImage(t *testing.T) {
	m := newTestModel(t)
	p := &pocContractProvider{started: make(chan struct{}, 4)}
	m.prov, m.model, m.agentOn, m.connected = p, "test-model", true, true
	m.cfg.Agent.Persist = false
	m.agentLoop.store = nil
	t.Cleanup(m.releaseAgentContext)
	m.startVerifiedRun("translate the picture", []provider.Image{{}})
	before := len(m.agentLoop.initialImages)
	m.agentLoop.contracting = false
	if err := m.agentLoop.run.WaitForContractInput("Which language?", time.Now()); err != nil {
		t.Fatal(err)
	}
	m.resumeVerifiedRunWithInput("French", nil)
	t.Logf("images before=%d after=%d err=%q", before, len(m.agentLoop.initialImages), m.errText)
	if before != 1 || len(m.agentLoop.initialImages) != 0 {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: a text-only clarification drops the original image")
}
