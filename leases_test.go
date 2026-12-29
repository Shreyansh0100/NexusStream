package main

import "testing"

func TestFencing(t *testing.T) {
	s := fresh()
	q := Request{Op: "heartbeat", Topic: "events", Group: "g", Member: "a", Time: 1}
	s.apply(q)
	q.Member = "b"
	s.apply(q)
	q.Member = "a"
	q.Op = "commit"
	q.Epoch = 1
	if s.apply(q).Error == "" {
		t.Fatal("accepted stale epoch")
	}
	q.Epoch = 2
	if s.apply(q).Error != "" {
		t.Fatal("owner rejected")
	}
	q.Time = 16000
	if s.apply(q).Error == "" {
		t.Fatal("expired lease accepted")
	}
	q.Member = "b"
	q.Op = "heartbeat"
	s.apply(q)
	q.Op = "commit"
	q.Epoch = s.Leases["events/g"].Epoch
	if s.apply(q).Error != "" {
		t.Fatal("failed takeover")
	}
}
