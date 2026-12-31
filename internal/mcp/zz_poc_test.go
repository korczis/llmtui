package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestPOC16_ServerPingStealsReply(t *testing.T) {
	cr, cw, _ := os.Pipe()
	sr, sw, _ := os.Pipe()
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
			if q.Method == "tools/call" {
				p, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": *q.ID, "method": "ping"})
				_, _ = sw.Write(append(p, '\n'))
			}
			res := `{"protocolVersion":"` + protocolVersion + `","serverInfo":{"name":"f","version":"1"},"capabilities":{}}`
			if q.Method == "tools/call" {
				res = `{"content":[{"type":"text","text":"REAL"}]}`
			}
			b, _ := json.Marshal(rpcResponse{JSONRPC: "2.0", ID: q.ID, Result: json.RawMessage(res)})
			_, _ = sw.Write(append(b, '\n'))
		}
	}()
	c := &StdioClient{cfg: ServerConfig{Name: "f"}, pending: map[int]chan rpcResponse{}, closed: make(chan struct{}), w: cw, r: bufio.NewReader(sr)}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := c.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	res, err := c.CallTool(ctx, "echo", json.RawMessage(`{}`))
	if err == nil && res.Content == "REAL" {
		t.Fatal("NOT REPRODUCED")
	}
	t.Logf("PROVEN: real reply lost: res=%+v err=%v", res, err)
}
