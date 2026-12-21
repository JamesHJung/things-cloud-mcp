package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The connector talks to /mcp statelessly: it never sends an Mcp-Session-Id.
// mcp-go v1.8.0 started answering a POST without a session ID with 400 in
// stateful mode, so a dependency bump can silently break every client unless
// the stateless contract is pinned over the wire. Calling newMCPServer() alone
// (as the stdio test does) cannot see this; the failure is in the transport.
func TestMCPHandlerAcceptsSessionlessRequests(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(newMCPHandler())
	t.Cleanup(srv.Close)

	post := func(t *testing.T, body string) (int, string) {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/mcp", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, string(b)
	}

	t.Run("initialize", func(t *testing.T) {
		code, body := post(t, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`)
		if code != http.StatusOK {
			t.Fatalf("initialize: status %d, body %s", code, body)
		}
		if !strings.Contains(body, `"serverInfo"`) {
			t.Fatalf("initialize: no serverInfo in %s", body)
		}
	})

	// A bare tools/list with no prior initialize and no session header is
	// exactly what a stateless client sends.
	t.Run("tools/list without a session", func(t *testing.T) {
		code, body := post(t, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
		if code != http.StatusOK {
			t.Fatalf("tools/list: status %d, body %s", code, body)
		}
		if !strings.Contains(body, "things_server_info") {
			t.Fatalf("tools/list did not return the registered tools: %s", body)
		}
	})
}
