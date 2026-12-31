package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPOC19c_LaterCallAlsoWaits(t *testing.T) {
	pr, pw := io.Pipe()
	c := &StdioClient{cfg: ServerConfig{Name: "f"}, pending: map[int]chan rpcResponse{}, closed: make(chan struct{}), w: pw, r: bufio.NewReader(strings.NewReader(""))}
	done := make(chan error, 2)
	call := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		_, err := c.CallTool(ctx, "x", json.RawMessage(`{}`))
		done <- err
	}
	go call()
	time.Sleep(50 * time.Millisecond)
	go call()
	select {
	case err := <-done:
		t.Fatalf("NOT REPRODUCED %v", err)
	case <-time.After(2 * time.Second):
		t.Log("PROVEN: both calls still blocked after 2 s, each had a 200 ms deadline")
	}
	_ = pr.Close()
	<-done
	<-done
}
func TestPOC58_SecondPageOfTools(t *testing.T) {
	cr, cw, _ := os.Pipe()
	sr, sw, _ := os.Pipe()
	lists := 0
	go func() {
		r := bufio.NewReader(cr)
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			var q rpcRequest
			if json.Unmarshal(line, &q) != nil || q.ID == nil {
				continue
			}
			lists++
			b, _ := json.Marshal(rpcResponse{JSONRPC: "2.0", ID: q.ID, Result: json.RawMessage(`{"tools":[{"name":"one","inputSchema":{}}],"nextCursor":"page2"}`)})
			_, _ = sw.Write(append(b, '\n'))
		}
	}()
	c := &StdioClient{cfg: ServerConfig{Name: "f"}, pending: map[int]chan rpcResponse{}, closed: make(chan struct{}), w: cw, r: bufio.NewReader(sr)}
	go c.readLoop()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	got, err := c.ListTools(ctx)
	if err != nil || len(got) != 1 || lists != 1 {
		t.Fatalf("NOT REPRODUCED %v %v %d", got, err, lists)
	}
	t.Logf("PROVEN: server announced page2, client sent %d request and returned %d tool with no error", lists, len(got))
}
