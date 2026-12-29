package main

import (
	"sync"
	"testing"
)

func TestRestart(t *testing.T) {
	d := t.TempDir()
	h, stop, e := persistent(d)
	if e != nil {
		t.Fatal(e)
	}
	var w sync.WaitGroup
	for i := 0; i < 12; i++ {
		w.Add(1)
		go func() {
			defer w.Done()
			if r := h(Request{Op: "put", Topic: "events", Value: "x"}); r.Error != "" {
				t.Error(r)
			}
		}()
	}
	w.Wait()
	stop()
	h, stop, e = persistent(d)
	if e != nil {
		t.Fatal(e)
	}
	defer stop()
	if n := len(h(Request{Op: "get", Topic: "events"}).Records); n != 12 {
		t.Fatal(n)
	}
}
