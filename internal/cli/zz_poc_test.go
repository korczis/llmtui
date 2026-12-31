package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPOC06_DryRunDeletes(t *testing.T) {
	d := t.TempDir()
	v := filepath.Join(d, "bin", "my-scripts.old")
	if err := os.MkdirAll(v, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(v, "precious.sh"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := executeSelf(t, "self", "install", "--dest", d, "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	if _, e := os.Stat(v); e == nil {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: unrelated directory deleted; output was:\n%s", out)
}
