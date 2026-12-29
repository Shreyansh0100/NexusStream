package main

import "testing"

func TestRetry(t *testing.T) {
	s := fresh()
	q := Request{Op: "put", Topic: "events", ID: "abc", Time: 1234}
	s.apply(q)
	s.apply(q)
	r := s.apply(Request{Op: "windows", Topic: "events", Count: 1000})
	if r.Info.(map[int64]int)[1000] != 1 {
		t.Fatal(r)
	}
}
