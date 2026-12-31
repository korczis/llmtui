package clipboard

import (
	"os/exec"
	"testing"
)

// The real clipboard is not read.
func TestPOC68_CapIsBypassed(t *testing.T) {
	var b cappedBuffer
	b.limit = 100
	cmd := exec.Command("head", "-c", "5000000", "/dev/zero")
	cmd.Stdout = &b
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if b.Len() <= b.limit {
		t.Fatalf("NOT REPRODUCED %d", b.Len())
	}
	t.Logf("PROVEN: limit %d bytes, buffer holds %d", b.limit, b.Len())
}
