package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web/* docs/*.md
var assets embed.FS

type nodeView struct {
	Group, Node           int
	Role                  string
	Term, Commit, Applied int
	Topics                map[string][]int
}

func sampleNodes(split bool) []nodeView {
	groups := 1
	if split {
		groups = partitions
	}
	nodes := make([]nodeView, groups*3)
	var wg sync.WaitGroup
	for idx := range nodes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			g, n := idx/3, idx%3+1
			x := nodeView{Group: g, Node: n, Role: "Unavailable"}
			defer func() { nodes[idx] = x }()
			addr := endpoint(n, false)
			if split {
				addr = replicaAddr(g, n, false)
			}
			r, e := call(addr, Request{Op: "health"})
			if e != nil || r.Error != "" {
				return
			}
			m, ok := r.Info.(map[string]any)
			if !ok {
				return
			}
			x.Term, x.Commit, x.Applied = number(m["term"]), number(m["commit_index"]), number(m["applied_index"])
			x.Role = fmt.Sprint(m["state"])
			raw, _ := json.Marshal(m["topics"])
			_ = json.Unmarshal(raw, &x.Topics)
		}()
	}
	wg.Wait()
	return nodes
}

type studioInput struct {
	Topic  string `json:"topic"`
	Key    string `json:"key"`
	Value  string `json:"value"`
	ID     string `json:"id"`
	Group  string `json:"group"`
	Part   int    `json:"part"`
	Offset int    `json:"offset"`
	Count  int    `json:"count"`
}

func studioJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func studioDecode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		studioJSON(w, 400, map[string]string{"error": "invalid JSON request"})
		return false
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		studioJSON(w, 400, map[string]string{"error": "request must contain one JSON object"})
		return false
	}
	return true
}
func studioOp(mode string, q Request) (Reply, error) {
	if mode == "split" {
		return shardCall(q)
	}
	return checked(q)
}
func studioMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/cluster", func(w http.ResponseWriter, r *http.Request) {
		studioJSON(w, 200, sampleNodes(r.URL.Query().Get("mode") == "split"))
	})
	mux.HandleFunc("GET /api/topics", func(w http.ResponseWriter, r *http.Request) {
		mode := r.URL.Query().Get("mode")
		if mode == "split" {
			nodes := sampleNodes(true)
			merged := map[string][]int{}
			for _, node := range nodes {
				if node.Role != "Leader" {
					continue
				}
				for name, parts := range node.Topics {
					if len(merged[name]) != partitions {
						merged[name] = make([]int, partitions)
					}
					if node.Group < len(parts) {
						merged[name][node.Group] = parts[node.Group]
					}
				}
			}
			studioJSON(w, 200, merged)
			return
		}
		rp, e := checked(Request{Op: "status"})
		if e != nil {
			studioJSON(w, 503, map[string]string{"error": e.Error()})
			return
		}
		studioJSON(w, 200, rp.Info)
	})
	mux.HandleFunc("POST /api/topics", func(w http.ResponseWriter, r *http.Request) {
		var in studioInput
		if !studioDecode(w, r, &in) {
			return
		}
		if !valid.MatchString(in.Topic) || in.Count < 1 || in.Count > 16 {
			studioJSON(w, 400, map[string]string{"error": "topic must be 1-64 safe characters and have 1-16 partitions"})
			return
		}
		if r.URL.Query().Get("mode") == "split" {
			studioJSON(w, 400, map[string]string{"error": "topic creation is disabled in independent-partition mode; use the existing events topic"})
			return
		}
		_, e := checked(Request{Op: "create", Topic: in.Topic, Count: in.Count})
		if e != nil {
			studioJSON(w, 409, map[string]string{"error": e.Error()})
			return
		}
		studioJSON(w, 201, map[string]any{"created": true, "topic": in.Topic, "partitions": in.Count})
	})
	mux.HandleFunc("POST /api/publish", func(w http.ResponseWriter, r *http.Request) {
		var in studioInput
		if !studioDecode(w, r, &in) {
			return
		}
		if !valid.MatchString(in.Topic) || strings.TrimSpace(in.Value) == "" || len(in.Value) > 8192 || len(in.Key) > 256 || len(in.ID) > 128 {
			studioJSON(w, 400, map[string]string{"error": "provide a valid topic, non-empty value (max 8 KiB), key (max 256 chars), and ID (max 128 chars)"})
			return
		}
		q := Request{Op: "put", Topic: in.Topic, Key: in.Key, Value: in.Value, ID: in.ID, Part: in.Part}
		if r.URL.Query().Get("mode") == "split" && q.Topic != "events" {
			studioJSON(w, 400, map[string]string{"error": "independent-partition mode accepts only the existing events topic"})
			return
		}
		rp, e := studioOp(r.URL.Query().Get("mode"), q)
		if e != nil {
			studioJSON(w, 503, map[string]string{"error": e.Error()})
			return
		}
		studioJSON(w, 200, map[string]any{"topic": in.Topic, "partition": rp.Part, "offset": rp.Offset, "id": in.ID})
	})
	mux.HandleFunc("POST /api/consume", func(w http.ResponseWriter, r *http.Request) {
		var in studioInput
		if !studioDecode(w, r, &in) {
			return
		}
		if !valid.MatchString(in.Topic) {
			studioJSON(w, 400, map[string]string{"error": "invalid topic"})
			return
		}
		if in.Group == "" {
			in.Group = "recruiter-demo"
		}
		if !valid.MatchString(in.Group) || in.Part < 0 || in.Part > 15 {
			studioJSON(w, 400, map[string]string{"error": "invalid consumer group or partition"})
			return
		}
		rp, e := studioOp(r.URL.Query().Get("mode"), Request{Op: "poll", Topic: in.Topic, Group: in.Group, Part: in.Part})
		if e != nil {
			studioJSON(w, 503, map[string]string{"error": e.Error()})
			return
		}
		lag, _ := studioOp(r.URL.Query().Get("mode"), Request{Op: "lag", Topic: in.Topic, Group: in.Group, Part: in.Part})
		studioJSON(w, 200, map[string]any{"topic": in.Topic, "group": in.Group, "partition": in.Part, "nextOffset": rp.Offset, "records": rp.Records, "lag": lag.Info})
	})
	mux.HandleFunc("POST /api/commit", func(w http.ResponseWriter, r *http.Request) {
		var in studioInput
		if !studioDecode(w, r, &in) {
			return
		}
		if !valid.MatchString(in.Topic) || !valid.MatchString(in.Group) || in.Part < 0 || in.Part > 15 || in.Offset < 0 {
			studioJSON(w, 400, map[string]string{"error": "invalid commit request"})
			return
		}
		rp, e := studioOp(r.URL.Query().Get("mode"), Request{Op: "commit", Topic: in.Topic, Group: in.Group, Part: in.Part, Offset: in.Offset})
		if e != nil {
			studioJSON(w, 409, map[string]string{"error": e.Error()})
			return
		}
		studioJSON(w, 200, map[string]any{"committed": rp.Offset})
	})
	mux.Handle("GET /web/", http.FileServer(http.FS(assets)))
	docsFS, _ := fs.Sub(assets, "docs")
	mux.Handle("GET /docs/", http.StripPrefix("/docs/", http.FileServer(http.FS(docsFS))))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		b, _ := assets.ReadFile("web/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:8787" && r.Host != "localhost:8787" {
			http.Error(w, "local only", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method != "GET" && r.Method != "POST" {
			http.Error(w, "method not allowed", 405)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func init() {
	commands["studio"] = func(ctx context.Context, _ []string) error {
		srv := &http.Server{Addr: "127.0.0.1:8787", Handler: studioMux(), ReadHeaderTimeout: 3 * time.Second}
		stop := context.AfterFunc(ctx, func() { _ = srv.Close() })
		defer stop()
		fmt.Println("NexusStream Control Center http://127.0.0.1:8787")
		if e := srv.ListenAndServe(); e != http.ErrServerClosed {
			return e
		}
		return nil
	}
	commands["traffic"] = func(ctx context.Context, a []string) error {
		if len(a) != 1 {
			return fmt.Errorf("traffic SECONDS")
		}
		n, e := strconv.Atoi(a[0])
		if e != nil || n < 1 || n > 600 {
			return fmt.Errorf("choose 1..600 seconds")
		}
		topics := []string{"orders", "payments", "shipments"}
		for _, name := range topics {
			if _, e := checked(Request{Op: "create", Topic: name, Count: 3}); e != nil {
				return e
			}
		}
		for tick := 0; tick < n*4; tick++ {
			name := topics[tick%3]
			items := make([]string, 1+rand.IntN(36))
			for i := range items {
				items[i] = strings.Join([]string{name, strconv.Itoa(tick), strconv.Itoa(i)}, "-")
			}
			q := makeBatch(items)
			q.Topic = name
			q.Part = rand.IntN(3)
			if _, e := checked(q); e != nil {
				return e
			}
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(250 * time.Millisecond):
			}
		}
		return nil
	}
}
