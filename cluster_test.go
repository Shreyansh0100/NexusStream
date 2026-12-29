package main

import (
	"bytes"
	"io"
	"testing"
)

func TestSnapshot(t *testing.T) {
	m := machine{s: fresh()}
	m.s.apply(Request{Op: "put", Topic: "events"})
	snap, e := m.Snapshot()
	if e != nil {
		t.Fatal(e)
	}
	m.s = fresh()
	if e = m.Restore(io.NopCloser(bytes.NewReader(snap.(image)))); e != nil || len(m.s.Topics["events"][0]) != 1 {
		t.Fatal(e)
	}
}
