package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPOC46_AllowlistedWriters(t *testing.T) {
	d := t.TempDir()
	pocW(t, d, "m", "0 string AB poc\n", 0o644)
	pocAuto(t, r0(d), "file -C -m m")
	if _, err := os.Stat(filepath.Join(d, "m.mgc")); err != nil {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: file -C wrote m.mgc without approval")
}
