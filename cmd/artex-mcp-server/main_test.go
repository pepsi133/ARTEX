package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewAPIClientValidation(t *testing.T) {
	for _, bad := range []string{
		"",
		"   ",
		"file:///etc/passwd",
		"ftp://example.com",
		"http://user:pass@127.0.0.1:8787",
		"not-a-url",
	} {
		if _, err := newAPIClient(bad, "tok"); err == nil {
			t.Errorf("newAPIClient(%q) succeeded, want error", bad)
		}
	}
	c, err := newAPIClient("http://127.0.0.1:8787/", "secret-token")
	if err != nil {
		t.Fatalf("valid URL rejected: %v", err)
	}
	if c.baseURL != "http://127.0.0.1:8787" {
		t.Fatalf("baseURL = %q, want trimmed", c.baseURL)
	}
}

func TestAPIClientRefusesRedirectsAndRedactsToken(t *testing.T) {
	const secret = "artex-jwt-super-secret-value"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/redirect":
			http.Redirect(w, r, "http://evil.invalid/steal", http.StatusFound)
		case "/api/fail":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("echoed " + secret + " postgres://u:pw@db/artex"))
		}
	}))
	defer ts.Close()

	c, err := newAPIClient(ts.URL, secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.do(context.Background(), http.MethodGet, "/api/redirect", nil); err == nil || !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("expected redirect refusal, got %v", err)
	}
	_, err = c.do(context.Background(), http.MethodGet, "/api/fail", nil)
	if err == nil {
		t.Fatal("expected HTTP 500 error")
	}
	if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), ":pw@") {
		t.Fatalf("sensitive secret leaked in error: %v", err)
	}
}

func TestMCPStdioServeFullProtocolAndTools(t *testing.T) {
	const token = "bearer-test-token-123"
	var seenAuth []string
	var seenPaths []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = append(seenAuth, r.Header.Get("Authorization"))
		seenPaths = append(seenPaths, r.Method+" "+r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/health":
			_, _ = w.Write([]byte(`{"ok":true,"version":"1.0"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/tasks":
			_, _ = w.Write([]byte(`{"tasks":[{"id":"12","status":"running"}],"active":"12"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/tasks":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("bad create body: %v", err)
			}
			if body["task_mode"] != "coverage" || body["coverage_profile"] != "web_api" {
				t.Errorf("unexpected create payload: %#v", body)
			}
			if v, ok := body["turbo"].(bool); !ok || v {
				t.Errorf("create payload turbo = %#v, want the JSON boolean false", body["turbo"])
			}
			_, _ = w.Write([]byte(`{"id":"13","status":"queued","task_mode":"coverage"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/tasks/12/coverage/frontier":
			_, _ = w.Write([]byte(`{"task_mode":"coverage","open_count":2,"total_count":5}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/exploration/findings":
			_, _ = w.Write([]byte(`{"findings":[{"id":9,"severity":"high"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/exploration/findings/9/retests":
			_, _ = w.Write([]byte(`{"retest":{"id":4,"status":"running"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		}
	}))
	defer ts.Close()

	client, err := newAPIClient(ts.URL, token)
	if err != nil {
		t.Fatal(err)
	}
	srv := newMCPServer(client)

	requests := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"artex_health","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"artex_create_task","arguments":{"description":"target https://app.test","goal":"audit api","task_mode":"coverage","coverage_profile":"web_api"}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"artex_get_task_frontier","arguments":{"task_id":"12","limit":25}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"artex_list_findings","arguments":{"task_id":"12"}}}`,
		`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"artex_start_finding_retest","arguments":{"finding_id":"9","notes":"verify fix"}}}`,
		`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"artex_get_task","arguments":{"task_id":"../etc/passwd"}}}`,
		`{"jsonrpc":"2.0","id":10,"method":"unknown/method"}`,
		`{not-valid-json`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.serve(context.Background(), strings.NewReader(requests), &out); err != nil {
		t.Fatalf("serve failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	// 12 input lines minus 1 notification = 11 responses.
	if len(lines) != 11 {
		t.Fatalf("got %d responses, want 11:\n%s", len(lines), out.String())
	}

	// Verify initialize.
	if !strings.Contains(lines[0], `"protocolVersion":"2024-11-05"`) {
		t.Errorf("bad initialize response: %s", lines[0])
	}
	// Verify tools/list exposes read/operator tools and never exposes approval bypass.
	if !strings.Contains(lines[2], `"artex_get_task_frontier"`) || strings.Contains(lines[2], `"decide_approval"`) {
		t.Errorf("unexpected tools/list: %s", lines[2])
	}
	// The Turbo switch belongs to the operator of the process. It is never a tool argument.
	if strings.Contains(strings.ToLower(lines[2]), "turbo") {
		t.Errorf("tools/list must not mention turbo: %s", lines[2])
	}
	// Verify path traversal task_id was rejected with isError:true and never hit HTTP server.
	if !strings.Contains(lines[8], `"isError":true`) || !strings.Contains(lines[8], "positive integer") {
		t.Errorf("expected invalid task_id error, got %s", lines[8])
	}
	// Verify unknown method (-32601) and parse error (-32700).
	if !strings.Contains(lines[9], `-32601`) {
		t.Errorf("expected -32601, got %s", lines[9])
	}
	if !strings.Contains(lines[10], `-32700`) {
		t.Errorf("expected -32700, got %s", lines[10])
	}

	for _, auth := range seenAuth {
		if auth != "Bearer "+token {
			t.Errorf("unexpected Authorization header: %q", auth)
		}
	}
	wantPaths := []string{
		"GET /api/health",
		"POST /api/tasks",
		"GET /api/tasks/12/coverage/frontier?limit=25",
		"GET /api/exploration/findings?task=12",
		"POST /api/exploration/findings/9/retests",
	}
	if strings.Join(seenPaths, "|") != strings.Join(wantPaths, "|") {
		t.Fatalf("seen paths = %#v, want %#v", seenPaths, wantPaths)
	}
}

func TestParseTurboEnv(t *testing.T) {
	for _, tc := range []struct {
		raw     string
		want    bool
		wantErr bool
	}{
		{"", false, false},
		{"   ", false, false},
		{"1", true, false},
		{"true", true, false},
		{"TRUE", true, false},
		{" true ", true, false},
		{"t", true, false},
		{"T", true, false},
		{"True", true, false},
		{"true\n", true, false},
		{"0", false, false},
		{"false", false, false},
		{"FALSE", false, false},
		{"f", false, false},
		{"F", false, false},
		{"False", false, false},
		{"yes", false, true},
		{"on", false, true},
		{"enabled", false, true},
		{"2", false, true},
		{"tru", false, true},
	} {
		got, err := parseTurboEnv(tc.raw)
		if (err != nil) != tc.wantErr {
			t.Errorf("parseTurboEnv(%q) error = %v, wantErr %v", tc.raw, err, tc.wantErr)
		}
		if got != tc.want {
			t.Errorf("parseTurboEnv(%q) = %v, want %v", tc.raw, got, tc.want)
		}
		if err != nil && !strings.Contains(err.Error(), turboEnv) {
			t.Errorf("parseTurboEnv(%q) error does not name %s: %v", tc.raw, turboEnv, err)
		}
	}
}

// The tool arguments carry the opposite turbo value in each case, to prove that
// only the switch of the server process decides what the client sends.
func TestCreateTaskTurboSwitch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		turbo bool
		args  string
	}{
		{"off", false, `{"description":"target https://app.test","goal":"audit api","turbo":true}`},
		{"on", true, `{"description":"target https://app.test","goal":"audit api","turbo":false}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body map[string]any
			reached := false
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/tasks" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
					w.WriteHeader(http.StatusNotFound)
					return
				}
				reached = true
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("bad create body: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"13","status":"queued"}`))
			}))
			defer ts.Close()

			client, err := newAPIClient(ts.URL, "tok")
			if err != nil {
				t.Fatal(err)
			}
			srv := newMCPServer(client)
			if tc.turbo {
				srv.turbo = true
			}
			if _, err := srv.callTool(context.Background(), "artex_create_task", json.RawMessage(tc.args)); err != nil {
				t.Fatalf("callTool failed: %v", err)
			}
			if !reached {
				t.Fatal("POST /api/tasks was not reached")
			}
			if v, ok := body["turbo"].(bool); !ok || v != tc.turbo {
				t.Errorf("create payload turbo = %#v, want the JSON boolean %v", body["turbo"], tc.turbo)
			}
		})
	}
}
