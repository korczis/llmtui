package selfupdate

import "testing"

func TestPOC18_Version(t *testing.T) {
	for _, p := range [][2]string{{"v1.0.22-3-gabc123", "v1.0.22"}, {"v1.0.22-rc10", "v1.0.22-rc9"}} {
		a, _ := ParseVersion(p[0])
		b, _ := ParseVersion(p[1])
		t.Logf("%s vs %s = %d", p[0], p[1], a.Compare(b))
		if a.Compare(b) >= 0 {
			t.Error("NOT REPRODUCED")
		}
	}
}
