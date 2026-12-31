package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/patrikcze/llmtui/internal/agent"
	"github.com/patrikcze/llmtui/internal/config"
	"github.com/patrikcze/llmtui/internal/provider"
)

func TestPOC23_TruncationOverridden(t *testing.T) {
	ex := cleanExecution()
	ex.Errors = append(ex.Errors, agent.NewError(agent.ErrorTruncated, "executor", errors.New("response was cut off by max_tokens")))
	det, conclusive := agent.EvaluateDeterministic(ex)
	plan := planAgentVerification(twoCriteriaResolvedRun(2), ex, config.VerifierModeAdaptive)
	if !conclusive || det.Verdict != agent.VerificationFailed || plan.Result.Verdict != agent.VerificationPassed {
		t.Fatalf("NOT REPRODUCED det=%v/%v plan=%v", det.Verdict, conclusive, plan.Result.Verdict)
	}
	t.Logf("PROVEN: deterministic=%v (%s) but the plan says %v (%s)", det.Verdict, det.Summary, plan.Result.Verdict, plan.Result.Summary)
}

type pocContractProvider struct {
	started chan struct{}
	calls   int
}

func (p *pocContractProvider) Name() string                      { return "poc" }
func (p *pocContractProvider) HealthCheck(context.Context) error { return nil }
func (p *pocContractProvider) ListModels(context.Context) ([]provider.ModelInfo, error) {
	return []provider.ModelInfo{{ID: "test-model"}}, nil
}
func (p *pocContractProvider) Chat(ctx context.Context, _ provider.ChatRequest) (<-chan provider.ChatEvent, error) {
	p.calls++
	p.started <- struct{}{}
	<-ctx.Done()
	return nil, ctx.Err()
}
func TestPOC24_SecondPromptStrands(t *testing.T) {
	m := newTestModel(t)
	p := &pocContractProvider{started: make(chan struct{}, 4)}
	m.prov, m.model, m.agentOn, m.connected = p, "test-model", true, true
	m.cfg.Agent.Verifier.Timeout = "5s"
	m.cfg.Agent.Persist = false
	m.agentLoop.store = nil
	t.Cleanup(m.releaseAgentContext)
	first := m.startVerifiedRun("request A", nil)
	if first == nil || !m.agentContracting() {
		t.Fatalf("setup: contracting=%v err=%q", m.agentContracting(), m.errText)
	}
	busy := m.busy()
	m.input.SetValue("request B")
	second := m.send()
	run := m.agentLoop.run
	t.Logf("busy during contract=%v; after B: run=%q contracting=%v stage=%v cmd nil=%v err=%q", busy, run.Request, m.agentContracting(), run.Stage, second == nil, m.errText)
	if busy || run.Request != "request B" || !m.agentContracting() || run.Stage != agent.StageTrigger {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: B replaced A while A's contracting flag stays set")
}

type pocCloser struct {
	provider.Provider
	closed bool
}

func (p *pocCloser) Close() error { p.closed = true; return nil }
func TestPOC36_ReloadAbandonsProvider(t *testing.T) {
	m := newTestModel(t)
	c := &pocCloser{Provider: m.prov}
	m.prov = c
	f := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(f, []byte("default_provider: ollama\nproviders:\n  ollama:\n    type: ollama\n    base_url: http://127.0.0.1:9\n    default_model: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.cfgPath = f
	m.input.SetValue("/config reload")
	m.runSlashCommand()
	if m.prov == provider.Provider(c) || c.closed {
		t.Fatalf("NOT REPRODUCED same=%v closed=%v err=%q", m.prov == provider.Provider(c), c.closed, m.errText)
	}
	t.Logf("PROVEN: provider replaced by %s, the old one was never closed", m.prov.Name())
}
func TestPOC37_CacheKeyIgnoresCredential(t *testing.T) {
	m := newTestModel(t)
	m.model = "m"
	name, pc, ok := m.cfg.ActiveProvider()
	if !ok {
		m.cfg.Providers = map[string]config.ProviderConfig{"gw": {Type: "openai-compatible", BaseURL: "http://gw/v1"}}
		m.cfg.DefaultProvider = "gw"
		name, pc, _ = m.cfg.ActiveProvider()
	}
	set := func(k string) { pc.APIKey = k; m.cfg.Providers[name] = pc }
	set("account-A")
	a := m.cacheKeyFromPrepared("hi", preparedRequest{})
	set("account-B")
	b := m.cacheKeyFromPrepared("hi", preparedRequest{})
	if a != b {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: cache key identical for two credentials")
}

var _ = time.Now
