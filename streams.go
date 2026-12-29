package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Count matching keys per event-time bucket. Count is the bucket width in ms.
func init() {
	extensions["windows"] = func(s *State, q Request) Reply {
		p := s.Topics[q.Topic]
		if p == nil || q.Count < 1 {
			return fail("provide topic and positive Count")
		}
		buckets := map[int64]int{}
		for _, a := range p {
			for _, x := range a {
				if q.Key == "" || q.Key == x.Key {
					buckets[x.Time/int64(q.Count)*int64(q.Count)]++
				}
			}
		}
		return Reply{Info: buckets}
	}
	commands["process"] = process
}
func checked(q Request) (Reply, error) {
	r, e := send(q)
	if e == nil && r.Error != "" {
		e = fmt.Errorf("%s", r.Error)
	}
	return r, e
}

// One consumer per partition. Invalid JSON is sent to a pre-created DLQ.
func process(ctx context.Context, a []string) error {
	if len(a) != 3 {
		return fmt.Errorf("process TOPIC PART GROUP")
	}
	part, e := strconv.Atoi(a[1])
	if e != nil {
		return e
	}
	q := Request{Op: "poll", Topic: a[0], Part: part, Group: a[2]}
	r, e := checked(q)
	if e != nil {
		return e
	}
	for i, x := range r.Records {
		next := r.Offset - len(r.Records) + i + 1
		if !json.Valid([]byte(x.Value)) {
			bad := Request{Op: "put", Topic: "dead", Value: x.Value, ID: fmt.Sprintf("%d-%d-%d", partition(q.Topic, 2147483647), part, next)}
			for attempt := 0; attempt < 3; attempt++ {
				if _, e = checked(bad); e == nil {
					break
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(100 * time.Millisecond << attempt):
				}
			}
			if e != nil {
				return e
			}
		} else if _, e = fmt.Fprintln(os.Stdout, x.Value); e != nil {
			return e
		}
		q.Op = "commit"
		q.Offset = next
		if _, e = checked(q); e != nil {
			return e
		}
	}
	return nil
}
