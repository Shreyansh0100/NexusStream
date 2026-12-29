package main

import (
	"context"
	"sync"
	"testing"
)

func TestBatchRecovery(t *testing.T) {
	d := t.TempDir()
	h, close, e := persistent(d)
	if e != nil {
		t.Fatal(e)
	}
	r := h(makeBatch([]string{"a", "b", "c"}))
	if r.Error != "" || r.Offset != 0 {
		t.Fatal(r)
	}
	if h(Request{Op: "batch", Topic: "events", Value: `["x",null]`}).Error == "" {
		t.Fatal("bad batch accepted")
	}
	close()
	h, close, e = persistent(d)
	if e != nil {
		t.Fatal(e)
	}
	defer close()
	r = h(Request{Op: "get", Topic: "events"})
	if r.Offset != 3 || r.Records[2].Value != "c" {
		t.Fatal(r)
	}
}
func TestBenchRemainder(t *testing.T) {
	old := send
	defer func() { send = old }()
	s := fresh()
	var mu sync.Mutex
	send = func(q Request) (Reply, error) { mu.Lock(); defer mu.Unlock(); return s.apply(q), nil }
	if e := commands["bench"](context.Background(), []string{"1000", "32"}); e != nil || len(s.Topics["events"][0]) != 1000 {
		t.Fatal(e)
	}
}
