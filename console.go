package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"
)

type sample struct {
	when   time.Time
	total  int
	leader string
}

func number(v any) int { n, _ := strconv.Atoi(fmt.Sprint(v)); return n }
func dashboard(prev sample) sample {
	fmt.Println("NEXUSSTREAM   /   BROKER CONSOLE                           ", time.Now().Format("15:04:05"))
	fmt.Println("────────────────────────────────────────────────────────────────────")
	var topics map[string]interface{}
	next := sample{}
	if os.Getenv("NS_CLUSTER") == "1" {
		fmt.Printf("%-7s %-13s %8s %10s %10s %9s\n", "NODE", "ROLE", "TERM", "COMMIT", "APPLIED", "BACKLOG")
		live := 0
		for i := 1; i <= 3; i++ {
			r, e := call(endpoint(i, false), Request{Op: "health"})
			if e != nil || r.Error != "" {
				fmt.Printf("%-7d unavailable\n", i)
				continue
			}
			live++
			m, _ := r.Info.(map[string]interface{})
			commit, applied := number(m["commit_index"]), number(m["applied_index"])
			fmt.Printf("%-7d %-13v %8v %10d %10d %9d\n", i, m["state"], m["term"], commit, applied, max(0, commit-applied))
			if m["state"] == "Leader" {
				topics, _ = m["topics"].(map[string]interface{})
				next.leader = fmt.Sprint(i)
			}
		}
		fmt.Printf("\nReachable %d/3   |   leader %s   |   local telemetry, possibly stale\n", live, next.leader)
	} else {
		r, e := checked(Request{Op: "status"})
		if e != nil {
			fmt.Println(e)
			return next
		}
		topics, _ = r.Info.(map[string]interface{})
	}
	names := []string{}
	for k := range topics {
		names = append(names, k)
	}
	sort.Strings(names)
	fmt.Println("\nTOPIC                        RETAINED     PARTITION COUNTS")
	for _, k := range names {
		a, _ := topics[k].([]interface{})
		n := 0
		for _, v := range a {
			n += number(v)
		}
		next.total += n
		fmt.Printf("%-28s %8d     %v\n", k, n, a)
	}
	next.when = time.Now()
	if topics == nil {
		fmt.Println("Waiting for leader telemetry")
		return sample{}
	}
	if !prev.when.IsZero() && prev.leader == next.leader {
		fmt.Printf("\nNet retained change  %+.1f records/s\n", float64(next.total-prev.total)/next.when.Sub(prev.when).Seconds())
	}
	return next
}
func init() {
	commands["status"] = func(context.Context, []string) error { return display(Request{Op: "status"}) }
	commands["watch"] = func(ctx context.Context, a []string) error {
		var prev sample
		for {
			if len(a) == 0 {
				fmt.Print("\033[2J\033[H")
			}
			prev = dashboard(prev)
			if len(a) > 0 {
				return nil
			}
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(time.Second):
			}
		}
	}
	commands["tail"] = func(ctx context.Context, a []string) error {
		if len(a) != 2 {
			return fmt.Errorf("tail TOPIC PART")
		}
		part, e := strconv.Atoi(a[1])
		if e != nil {
			return e
		}
		q := Request{Op: "bounds", Topic: a[0], Part: part}
		r, e := checked(q)
		if e != nil {
			return e
		}
		q.Op = "get"
		q.Offset = r.Offset
		enc := json.NewEncoder(os.Stdout)
		for ctx.Err() == nil {
			r, e = checked(q)
			if e != nil {
				return e
			}
			for i, v := range r.Records {
				if e = enc.Encode(map[string]any{"offset": q.Offset + i, "key": v.Key, "value": v.Value, "timestamp": v.Time}); e != nil {
					return e
				}
			}
			q.Offset = r.Offset
			if len(r.Records) == 0 {
				time.Sleep(500 * time.Millisecond)
			}
		}
		return nil
	}
}
