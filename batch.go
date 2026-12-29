package main

import (
	"context"
	"encoding/json"
	"fmt"
)

// A single Raft proposal or standalone journal entry, scoped to one partition.
// Reuse Value to encode a JSON string array without changing the old wire schema.
func init() {
	extensions["batch"] = func(s *State, q Request) Reply {
		p := s.Topics[q.Topic]
		if q.Part < 0 || q.Part >= len(p) || q.Key != "" {
			return fail("choose a valid partition, without Key")
		}
		var values []*string
		if json.Unmarshal([]byte(q.Value), &values) != nil || len(values) < 1 || len(values) > 128 {
			return fail("expected 1..128 strings")
		}
		for _, v := range values {
			if v == nil || len(*v) > 65536 {
				return fail("invalid batch item")
			}
		}
		s.trackTime(q)
		first := s.bounds(q).Next
		for _, v := range values {
			p[q.Part] = append(p[q.Part], Request{Op: "put", Topic: q.Topic, Part: q.Part, Value: *v, Time: q.Time})
		}
		s.trim(q)
		return Reply{Part: q.Part, Offset: first, Info: len(values)}
	}
	commands["batch"] = func(_ context.Context, a []string) error {
		if len(a) < 1 || len(a) > 128 {
			return fmt.Errorf("batch VALUE [VALUE ...] (max 128)")
		}
		return display(makeBatch(a))
	}
}
func makeBatch(a []string) Request {
	b, _ := json.Marshal(a)
	return Request{Op: "batch", Topic: "events", Value: string(b)}
}
