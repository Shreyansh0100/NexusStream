package main

import (
	"net"
	"testing"
	"time"
)

func TestReuse(t *testing.T) {
	p := make(pool, 1)
	c, x := net.Pipe()
	defer x.Close()
	p.release(c)
	if got, e := p.borrow("invalid"); e != nil || got != c {
		t.Fatal(e)
	}
	p <- idle{c, time.Now().Add(-time.Minute)}
	if _, e := p.borrow("invalid"); e == nil {
		t.Fatal("expired socket reused")
	}
}
