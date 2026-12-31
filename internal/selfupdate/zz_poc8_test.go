package selfupdate

import (
	"context"
	"runtime"
	"testing"
)

func TestPOC41b_OffersOlderRelease(t *testing.T) {
	srv, _ := fakeRelease(t, "v1.0.22", false)
	b := BuildInfo{Version: "v1.0.22-3-gabc123", OS: runtime.GOOS, Arch: runtime.GOARCH}
	r, err := Check(context.Background(), testClient(srv.URL), b, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("IsDevBuild=%v UpdateAvailable=%v", IsDevBuild(b.Version), r.UpdateAvailable)
	if !r.UpdateAvailable || IsDevBuild(b.Version) {
		t.Fatal("NOT REPRODUCED")
	}
	t.Log("PROVEN: v1.0.22 is offered as an update to a build made after it")
}
