package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStudioAssets(t *testing.T) {
	mux := studioMux()
	for _, path := range []string{"/", "/web/app.css", "/web/app.js", "/docs/ARCHITECTURE.md", "/docs/CONTROL_CENTER.md", "/docs/DEPLOYMENT.md"} {
		req := httptest.NewRequest("GET", "http://127.0.0.1:8787"+path, nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Fatal(path, w.Code)
		}
		req.Host = "external"
		w = httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != 403 {
			t.Fatal("external host")
		}
	}
}
func assertStudio(t *testing.T, mode string, n int) {
	w := httptest.NewRecorder()
	studioMux().ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1:8787/api/cluster?mode="+mode, nil))
	if w.Code != 200 || strings.Count(w.Body.String(), `"Role":"Leader"`) != n {
		t.Fatal(w.Body.String())
	}
}

func TestStudioRejectsInvalidMutations(t *testing.T) {
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{"topic":"bad name","count":3}`, 400},
		{`{"topic":"events","count":0}`, 400},
		{`{"topic":"events","count":3,"unexpected":true}`, 400},
	} {
		req := httptest.NewRequest("POST", "http://127.0.0.1:8787/api/topics", strings.NewReader(tc.body))
		w := httptest.NewRecorder()
		studioMux().ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatalf("body %s: got %d want %d (%s)", tc.body, w.Code, tc.status, w.Body.String())
		}
	}
}

func TestStudioEventPlaygroundUsesBrokerOperations(t *testing.T) {
	oldSend := send
	state := fresh()
	send = func(q Request) (Reply, error) { return state.apply(q), nil }
	defer func() { send = oldSend }()

	post := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "http://127.0.0.1:8787"+path, strings.NewReader(body))
		w := httptest.NewRecorder()
		studioMux().ServeHTTP(w, req)
		return w
	}
	created := post("/api/topics", `{"topic":"recruiter-orders","count":3}`)
	if created.Code != 201 {
		t.Fatalf("create topic: %d %s", created.Code, created.Body.String())
	}
	published := post("/api/publish", `{"topic":"events","key":"customer-42","value":"{\"type\":\"order.created\"}","id":"demo-42"}`)
	if published.Code != 200 {
		t.Fatalf("publish: %d %s", published.Code, published.Body.String())
	}
	var ack struct {
		Partition int `json:"partition"`
		Offset    int `json:"offset"`
	}
	if err := json.Unmarshal(published.Body.Bytes(), &ack); err != nil {
		t.Fatal(err)
	}
	if ack.Partition != partition("customer-42", 1) || ack.Offset != 0 {
		t.Fatalf("unexpected broker acknowledgement: %+v", ack)
	}
	polled := post("/api/consume", `{"topic":"events","group":"recruiter-demo","part":0}`)
	if polled.Code != 200 || !strings.Contains(polled.Body.String(), `order.created`) {
		t.Fatalf("poll: %d %s", polled.Code, polled.Body.String())
	}
	committed := post("/api/commit", `{"topic":"events","group":"recruiter-demo","part":0,"offset":1}`)
	if committed.Code != 200 || state.Offsets["events/recruiter-demo/0"] != 1 {
		t.Fatalf("commit: %d %s", committed.Code, committed.Body.String())
	}
}
