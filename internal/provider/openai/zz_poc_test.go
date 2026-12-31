package openai

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/patrikcze/llmtui/internal/provider"
	"github.com/patrikcze/llmtui/internal/testutil"
)

func TestPOC15_StreamErrorSwallowed(t *testing.T) {
	srv := testutil.NewHTTPServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n\ndata: {\"error\":{\"message\":\"out of memory\"}}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	ev, err := New("t", srv.URL+"/v1", "").Chat(context.Background(), provider.ChatRequest{Model: "m", Stream: true, Messages: []provider.Message{{Role: provider.RoleUser, Content: "hi"}}})
	if err != nil {
		t.Fatal(err)
	}
	text, _, err := collect(t, ev)
	if err != nil {
		t.Fatalf("NOT REPRODUCED %v", err)
	}
	t.Logf("PROVEN: server error swallowed, reply %q delivered as success", text)
}
