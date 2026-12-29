package main

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// Check the complete ordered contents and every replica's progress. This
// test expects a fresh cluster with no concurrent unrelated client traffic.
func checkShards(context.Context, []string) error {
	for p := 0; p < partitions; p++ {
		expected := []string{"before-" + strconv.Itoa(p), "during-election", "during-quorum-loss"}
		if p == 0 {
			expected = []string{"before-0", "replacement", "recovered"}
		}
		r, e := shardCall(Request{Op: "get", Topic: "events", Part: p})
		if e != nil {
			return e
		}
		if r.Error != "" || len(r.Records) != len(expected) || r.Offset != len(expected) {
			return fmt.Errorf("P%d unexpected result %+v", p, r)
		}
		for i, v := range expected {
			if r.Records[i].Value != v || r.Records[i].Part != p {
				return fmt.Errorf("P%d mismatch at %d", p, i)
			}
		}
		until := time.Now().Add(12 * time.Second)
		for i := 1; i <= 3; i++ {
			for {
				h, e := call(replicaAddr(p, i, false), Request{Op: "health"})
				if e == nil && h.Error == "" {
					m, _ := h.Info.(map[string]any)
					topics, _ := m["topics"].(map[string]any)
					a, _ := topics["events"].([]any)
					if len(a) == partitions && number(a[p]) == len(expected) && number(m["applied_index"]) == number(m["commit_index"]) {
						break
					}
				}
				if time.Now().After(until) {
					return fmt.Errorf("P%d replica %d did not catch up", p, i)
				}
				time.Sleep(100 * time.Millisecond)
			}
		}
		fmt.Printf("PASS: P%d ordered read, 3 replicas reporting expected count and no backlog\n", p)
	}
	return nil
}
func init() { commands["shardcheck"] = checkShards }
