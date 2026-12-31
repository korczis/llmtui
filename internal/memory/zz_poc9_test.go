package memory

import (
	"path/filepath"
	"sync"
	"testing"
)

func TestPOC62_ConcurrentAddLosesSnippet(t *testing.T) {
	p := filepath.Join(t.TempDir(), "m.yaml")
	lost := 0
	for i := 0; i < 50; i++ {
		s := NewStore(filepath.Join(filepath.Dir(p), string(rune('a'+i%26))+string(rune('a'+i/26))+".yaml"), 100)
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for j, x := range []string{"one", "two"} {
			wg.Add(1)
			go func() { defer wg.Done(); _, errs[j] = NewStore(s.path, 100).Add(x) }()
		}
		wg.Wait()
		got, err := s.Load()
		if errs[0] == nil && errs[1] == nil && err == nil && len(got) == 1 {
			lost++
		}
	}
	if lost == 0 {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: in %d of 50 rounds both adds reported success and one snippet was gone", lost)
}
