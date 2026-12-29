package main

import "testing"

func TestGroup(t *testing.T) {
	s := fresh()
	s.apply(Request{Op: "create", Topic: "orders", Count: 3})
	r := s.apply(Request{Op: "put", Topic: "orders", Key: "abc"})
	q := Request{Op: "poll", Group: "billing", Topic: "orders", Part: r.Part}
	if len(s.apply(q).Records) != 1 {
		t.Fatal(r)
	}
	q.Op = "commit"
	q.Offset = 1
	s.apply(q)
	q.Op = "poll"
	if len(s.apply(q).Records) != 0 {
		t.Fatal("replay")
	}
	q.Group = "shipping"
	if len(s.apply(q).Records) != 1 {
		t.Fatal("cross group")
	}
}
