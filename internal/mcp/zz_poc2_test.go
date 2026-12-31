package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

func TestPOC19b_WriteIgnoresDeadline(t *testing.T) {
	pr, pw := io.Pipe()
	c := &StdioClient{cfg: ServerConfig{Name: "f"}, pending: map[int]chan rpcResponse{}, closed: make(chan struct{}), w: pw, r: bufio.NewReader(strings.NewReader(""))}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- c.write(ctx, rpcRequest{JSONRPC: "2.0", Method: "x", Params: json.RawMessage(`{}`)}) }()
	select {
	case err := <-done:
		t.Fatalf("NOT REPRODUCED %v", err)
	case <-time.After(2 * time.Second):
		t.Log("PROVEN: write still blocked 1.8 s after its 200 ms deadline")
	}
	_ = pr.Close()
	<-done
}
