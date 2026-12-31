package taskgraph

import (
	"testing"
	"time"
)

func TestPOC26_TransitiveEphemeral(t *testing.T) {
	limit := Usage{ModelRequests: 1, Tokens: 100}
	n := func(id string, dep ...string) Node {
		x := Node{ID: id, Objective: "o", Effect: EffectRead, Criteria: []string{"c"}, MaxAttempts: 3, Outputs: []Output{{Name: "out", Type: "text"}}, Limits: limit}
		for _, d := range dep {
			x.DependsOn = append(x.DependsOn, d)
			x.Inputs = append(x.Inputs, d+"/out")
		}
		return x
	}
	g, err := New(Spec{Version: SchemaVersion, ID: "g1", Goal: "goal", Nodes: []Node{n("a"), n("b", "a"), n("c", "b")}}, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	b := Usage{ModelRequests: 20, Tokens: 10000}
	r, err := NewRun(g, Options{Budget: b})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, id := range []string{"a", "b"} {
		a, err := r.Start(id, now)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Finish(a, Outcome{State: StateSucceeded, Evidence: map[int]string{0: "ok"}, Artifacts: []Artifact{{Name: "out", Type: "text", Ref: "mem:" + id, Digest: "d", Ephemeral: true}}}, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.Start("c", now); err != nil {
		t.Fatal(err)
	}
	x, err := RestoreRun(r.Snapshot("g1", "/w", "off", 1, now, now), RestoreOptions{Workspace: "/w", PolicyIsolationMode: "off", Budget: b})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("a=%v b=%v c=%v ready=%v", x.Status("a").State, x.Status("b").State, x.Status("c").State, x.Ready())
	if x.Status("a").State != StateSucceeded || x.Status("b").State != StatePending {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: b must rerun but its input from a is gone and a is not scheduled")
}
