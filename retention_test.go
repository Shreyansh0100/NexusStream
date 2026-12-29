package main

import "testing"

func TestRetention(t *testing.T) {
	d := t.TempDir()
	h, stop, e := persistent(d)
	if e != nil {
		t.Fatal(e)
	}
	h(Request{Op: "retain", Topic: "events", Count: 2})
	h(makeBatch([]string{"a", "b", "c"}))
	r := h(Request{Op: "put", Topic: "events", Time: 77, Value: "d"})
	if r.Offset != 3 {
		t.Fatal(r)
	}
	stop()
	h, stop, e = persistent(d)
	if e != nil {
		t.Fatal(e)
	}
	defer stop()
	q := Request{Op: "get", Topic: "events"}
	if r = h(q); r.Error == "" || r.Offset != 2 {
		t.Fatal(r)
	}
	q.Offset = 2
	if r = h(q); r.Offset != 4 || r.Records[0].Value != "c" {
		t.Fatal(r)
	}
	q.Op = "seek"
	q.Offset = 77
	if r = h(q); r.Offset != 3 {
		t.Fatal(r)
	}
	q.Op = "poll"
	q.Group = "fresh"
	if r = h(q); len(r.Records) != 2 {
		t.Fatal(r)
	}
}
