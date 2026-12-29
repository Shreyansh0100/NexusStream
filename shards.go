package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"
)

const partitions = 3

var leaders [partitions]atomic.Int32

func replicaAddr(part, node int, peer bool) string {
	port := 17400 + part*10 + node
	if peer {
		port += 100
	}
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}
func validateShard(q Request, p int) error {
	switch q.Op {
	case "health":
		return nil
	case "put", "batch", "gzip", "get", "bounds", "seek", "retain", "poll", "commit", "lag", "windows":
	default:
		return fmt.Errorf("unsupported partition operation %q", q.Op)
	}
	if q.Topic != "events" || q.Part != p {
		return fmt.Errorf("wrong partition or topic")
	}
	if q.Op == "put" && q.Key != "" && partition(q.Key, partitions) != p {
		return fmt.Errorf("wrong partition for key")
	}
	return nil
}
func replica(ctx context.Context, a []string) error {
	if len(a) != 3 {
		return fmt.Errorf("replica PART NODE ROOT")
	}
	p, e := strconv.Atoi(a[0])
	if e != nil || p < 0 || p >= partitions {
		return fmt.Errorf("partition must be 0..2")
	}
	n, e := strconv.Atoi(a[1])
	if e != nil || n < 1 || n > 3 {
		return fmt.Errorf("node must be 1..3")
	}
	return serveGroup(ctx, n, filepath.Join(a[2], fmt.Sprintf("partition%d/node%d", p, n)), p)
}

// Discover one group independently. An RPC failure after a send is ambiguous:
// the caller can retry a write with a stable ID and identical partition key.
func shardCall(q Request) (Reply, error) {
	if q.Op == "put" && q.Key != "" {
		q.Part = partition(q.Key, partitions)
	}
	p := q.Part
	if p < 0 || p >= partitions {
		return Reply{}, fmt.Errorf("partition out of range")
	}
	if e := validateShard(q, p); e != nil {
		return Reply{}, e
	}
	cache := &leaders[p]
	until := time.Now().Add(10 * time.Second)
	for time.Now().Before(until) {
		n := int(cache.Load())
		if n == 0 {
			for i := 1; i <= 3; i++ {
				r, e := call(replicaAddr(p, i, false), Request{Op: "health"})
				if e != nil {
					continue
				}
				if r.Error != "" {
					return r, nil
				}
				if r.Leader == strconv.Itoa(i) {
					n = i
					cache.Store(int32(i))
					break
				}
			}
			if n == 0 {
				time.Sleep(100 * time.Millisecond)
				continue
			}
		}
		r, e := call(replicaAddr(p, n, false), q)
		if e != nil || r.Error != "" {
			cache.CompareAndSwap(int32(n), 0)
		}
		if r.Error == "redirect" || (e != nil && readOnly(q.Op)) {
			time.Sleep(80 * time.Millisecond)
			continue
		}
		return r, e
	}
	return Reply{}, fmt.Errorf("partition %d has no reachable leader", p)
}
func topology(context.Context, []string) error {
	fmt.Println("PART  NODE  ROLE        TERM   COMMIT  APPLIED  RETAINED")
	for p := 0; p < partitions; p++ {
		for i := 1; i <= 3; i++ {
			r, e := call(replicaAddr(p, i, false), Request{Op: "health"})
			if e != nil || r.Error != "" {
				fmt.Printf("%4d  %4d  unavailable\n", p, i)
				continue
			}
			m, _ := r.Info.(map[string]any)
			topics, _ := m["topics"].(map[string]any)
			a, _ := topics["events"].([]any)
			if len(a) != partitions {
				return fmt.Errorf("unexpected topic layout")
			}
			fmt.Printf("%4d  %4d  %-10v %5v %8v %8v %9v\n", p, i, m["state"], m["term"], m["commit_index"], m["applied_index"], a[p])
		}
	}
	return nil
}
func init() {
	commands["replica"] = replica
	commands["topology"] = topology
	commands["shard"] = func(_ context.Context, a []string) error {
		if len(a) != 1 {
			return fmt.Errorf("shard 'JSON'")
		}
		q := Request{Topic: "events"}
		if e := json.Unmarshal([]byte(a[0]), &q); e != nil {
			return e
		}
		r, e := shardCall(q)
		if e != nil {
			return e
		}
		if r.Error != "" {
			return fmt.Errorf("%s", r.Error)
		}
		return json.NewEncoder(os.Stdout).Encode(r)
	}
}
