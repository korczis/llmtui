package redact

import (
	"strings"
	"testing"
)

func TestPOC56_RealTokenShapes(t *testing.T) {
	fake := "ghp_" + strings.Repeat("a1B2", 9)
	for _, s := range []string{"cloned with " + fake, "github_pat_" + strings.Repeat("a1B2", 9), `{"password": "hunter2hunter2"}`} {
		if out := Secrets(s); out != s {
			t.Fatalf("NOT REPRODUCED %q", out)
		}
	}
	t.Logf("control: ghp- form gives %q", Secrets("ghp-"+strings.Repeat("a1B2", 9)))
	t.Log("PROVEN: ghp_, github_pat_ and JSON password values pass through unchanged (made-up values)")
}
