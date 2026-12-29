package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"
)

func cleanTest(t *testing.T) {
	for _, key := range []string{"NS_CLUSTER", "NS_SERVICE", "NS_METRICS_PORT", "NS_TLS", "NS_PRODUCER", "NS_READER"} {
		t.Setenv(key, "")
	}
	t.Setenv("NS_TOKEN", "integration")
	t.Setenv("NS_GZIP", "1")
}
func TestTCPWorkflow(t *testing.T) {
	cleanTest(t)
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	addr := l.Addr().String()
	l.Close()
	t.Setenv("NS_ADDR", addr)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	d := t.TempDir()
	go func() { done <- run(ctx, []string{"serve", d}) }()
	defer func() {
		cancel()
		if e := <-done; e != nil {
			t.Error(e)
		}
	}()
	for i := 0; i < 100; i++ {
		if _, e = checked(Request{Op: "status"}); e == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e != nil {
		t.Fatal(e)
	}
	for _, a := range [][]string{{"help"}, {"request", `{"Op":"create","Topic":"dead","Count":1}`}, {"put", "invalid-json"}, {"batch", "1", "2"}, {"process", "events", "0", "billing"}, {"status"}, {"get"}, {"watch", "once"}, {"request", `{"Op":"create","Topic":"audit","Count":1}`}, {"audit", "write", "audit", "0", "222"}, {"audit", "check", "audit", "0", "222"}, {"bench", "40", "8"}} {
		if e := run(ctx, a); e != nil {
			t.Fatal(a, e)
		}
	}
	r, e := checked(Request{Op: "get", Topic: "dead"})
	if e != nil || len(r.Records) != 1 {
		t.Fatal(e, r)
	}
	var w sync.WaitGroup
	for i := 0; i < 8; i++ {
		w.Add(1)
		go func() {
			defer w.Done()
			for j := 0; j < 5; j++ {
				_, e := checked(Request{Op: "put", Topic: "events", ID: fmt.Sprint(j), Value: "retry"})
				if e != nil {
					t.Error(e)
				}
			}
		}()
	}
	w.Wait()
	if r, e := checked(Request{Op: "get", Topic: "events"}); e != nil || r.Offset != 48 {
		t.Fatal(e, r.Offset)
	}
}
func TestLocalRaft(t *testing.T) {
	if os.Getenv("NS_INTEGRATION") != "1" {
		t.Skip("requires exclusive local ports")
	}
	cleanTest(t)
	t.Setenv("NS_CLUSTER", "1")
	var listeners []net.Listener
	for i := 1; i <= 3; i++ {
		for _, peer := range []bool{false, true} {
			l, e := net.Listen("tcp", endpoint(i, peer))
			if e != nil {
				t.Fatal(e)
			}
			listeners = append(listeners, l)
		}
	}
	for _, l := range listeners {
		l.Close()
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait(); cached.Store(0) }()
	for i := 1; i <= 3; i++ {
		d := t.TempDir()
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := node(ctx, []string{strconv.Itoa(i), d}); e != nil {
				t.Error(e)
			}
		}()
	}
	for _, a := range [][]string{{"status"}, {"audit", "write", "events", "0", "160"}, {"audit", "check", "events", "0", "160"}, {"watch", "once"}} {
		if e := run(ctx, a); e != nil {
			t.Fatal(e)
		}
	}
	assertStudio(t, "shared", 1)
}
