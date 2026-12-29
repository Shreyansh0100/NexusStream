package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math/rand"
	"testing"
)

func TestConsumerErrors(t *testing.T) {
	old := send
	defer func() { send = old }()
	ctx := context.Background()
	for _, a := range [][]string{{"consume"}, {"consume", "events", "bad", "g", "2"}, {"consume", "events", "0", "g", "0"}, {"traffic"}, {"traffic", "601"}} {
		if run(ctx, a) == nil {
			t.Fatal(a)
		}
	}
	send = func(q Request) (Reply, error) { return fail("unavailable"), nil }
	if run(ctx, []string{"consume", "events", "0", "g", "1"}) == nil {
		t.Fatal("ignored poll failure")
	}
	send = func(q Request) (Reply, error) {
		if q.Op == "commit" {
			return fail("expired lease"), nil
		}
		return Reply{Records: []Request{{Value: "v"}}, Offset: 1}, nil
	}
	if drain(ctx, Request{}, 1, io.Discard) == nil {
		t.Fatal("ignored commit failure")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if drain(cancelled, Request{}, 1, io.Discard) == nil {
		t.Fatal("ignored cancellation")
	}
}
func TestTraffic(t *testing.T) {
	old := send
	defer func() { send = old }()
	s := fresh()
	send = func(q Request) (Reply, error) { return s.apply(q), nil }
	if e := run(context.Background(), []string{"traffic", "1"}); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"orders", "payments", "shipments"} {
		n := 0
		for _, p := range s.Topics[name] {
			n += len(p)
		}
		if n == 0 {
			t.Fatal(name)
		}
	}
	if run(context.Background(), []string{"traffic", "1"}) == nil {
		t.Fatal("traffic must not reuse topics")
	}
}
func TestSeekAgainstScan(t *testing.T) {
	rng := rand.New(rand.NewSource(123))
	m := machine{s: fresh()}
	m.s.apply(Request{Op: "retain", Topic: "events", Count: 25})
	for i := 0; i < 300; i++ {
		q := Request{Op: "put", Topic: "events", Time: int64(i + rng.Intn(8))}
		m.s.apply(q)
		if i%25 == 0 {
			snap, e := m.Snapshot()
			if e != nil {
				t.Fatal(e)
			}
			if e = m.Restore(io.NopCloser(bytes.NewReader(snap.(image)))); e != nil {
				t.Fatal(e)
			}
		}
		q.Op = "seek"
		q.Offset = i - 10 + rng.Intn(20)
		b := m.s.bounds(q)
		want := b.Next
		for j, x := range m.s.Topics["events"][0] {
			if x.Time >= int64(q.Offset) {
				want = b.Start + j
				break
			}
		}
		if r := m.s.apply(q); r.Offset != want {
			t.Fatalf("step %d got %d want %d", i, r.Offset, want)
		}
	}
}
func BenchmarkTimestampSeek(b *testing.B) {
	for _, n := range []int{1000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := fresh()
			for i := 0; i < n; i++ {
				s.apply(Request{Op: "put", Topic: "events", Time: int64(i)})
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				r := s.apply(Request{Op: "seek", Topic: "events", Offset: n - 2})
				if r.Offset != n-2 {
					b.Fatal(r)
				}
			}
		})
	}
}
