package rag

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPOC32_SymlinkedSecretIndexed(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, ".env"), []byte("DB_LOGIN=marker123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".env", filepath.Join(d, "notes.txt")); err != nil {
		t.Fatal(err)
	}
	idx, skipped, err := Build(BuildConfig{Root: d, MaxFileKB: 100, MaxTotalMB: 10})
	if err != nil {
		t.Fatal(err)
	}
	r := idx.Search("marker123", 5)
	if len(r) == 0 {
		t.Fatalf("NOT REPRODUCED skipped=%d", skipped)
	}
	t.Logf("PROVEN: .env (skipped=%d) is retrievable as %+v", skipped, r[0])
}
