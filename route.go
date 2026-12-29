package main

import (
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

var cached atomic.Int32

func init() { send = route }

// A redirect is a definite rejection. Transport failures can be ambiguous:
// invalidate the route without automatically duplicating a write.
func route(q Request) (Reply, error) {
	if os.Getenv("NS_CLUSTER") != "1" {
		return call(address(), q)
	}
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		n := cached.Load()
		if n == 0 {
			for i := 1; i <= 3; i++ {
				h, e := call(endpoint(i, false), Request{Op: "health"})
				if e != nil {
					continue
				}
				if h.Error != "" {
					return h, nil
				}
				if h.Leader == fmt.Sprint(i) {
					n = int32(i)
					cached.Store(n)
					break
				}
			}
			if n == 0 {
				time.Sleep(120 * time.Millisecond)
				continue
			}
		}
		r, e := call(endpoint(int(n), false), q)
		if e != nil || r.Error == "redirect" {
			cached.CompareAndSwap(n, 0)
			if e == nil || readOnly(q.Op) {
				time.Sleep(50 * time.Millisecond)
				continue
			}
		}
		return r, e
	}
	return Reply{}, fmt.Errorf("leader unavailable")
}
func readOnly(op string) bool {
	switch op {
	case "health", "status", "poll", "lag", "get", "windows", "bounds", "seek":
		return true
	}
	return false
}
