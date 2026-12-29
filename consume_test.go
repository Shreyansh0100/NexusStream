package main

import (
	"bytes"
	"context"
	"io"
	"strconv"
	"testing"
)

func TestPageCheckpoint(t *testing.T) {
	old := send
	defer func() { send = old }()
	s := fresh()
	send = func(q Request) (Reply, error) { return s.apply(q), nil }
	for i := 0; i < 205; i++ {
		s.apply(Request{Op: "put", Topic: "events", Value: strconv.Itoa(i)})
	}
	q := Request{Op: "lag", Topic: "events", Group: "orders"}
	ctx := context.Background()
	if drain(ctx, q, 1, brokenWriter{}) == nil || s.apply(q).Offset != 0 {
		t.Fatal("committed failed output")
	}
	var buf bytes.Buffer
	if drain(ctx, q, 2, &buf) != nil || s.apply(q).Offset != 200 {
		t.Fatal("wrong checkpoint")
	}
	if drain(ctx, q, 2, &buf) != nil || s.apply(q).Offset != 205 || bytes.Count(buf.Bytes(), []byte{10}) != 205 {
		t.Fatal("wrong resume")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSeekClockRegression(t *testing.T) {
	s := fresh()
	for _, v := range []int64{10, 90, 20, 30, 40} {
		s.apply(Request{Op: "put", Time: v, Topic: "events"})
	}
	q := Request{Op: "seek", Topic: "events", Offset: 35}
	if s.apply(q).Offset != 1 {
		t.Fatal("missed earlier match")
	}
	s.apply(Request{Op: "retain", Topic: "events", Count: 3})
	if s.apply(q).Offset != 4 {
		t.Fatal("retention broke seek")
	}
}
