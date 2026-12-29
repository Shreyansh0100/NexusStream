package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// A deterministic sequence makes missing, reordered and duplicated messages visible.
func audit(ctx context.Context, a []string) error {
	if len(a) != 4 {
		return fmt.Errorf("audit write|check TOPIC START COUNT")
	}
	start, e := strconv.Atoi(a[2])
	if e != nil || start < 0 || start > 1000000 {
		return fmt.Errorf("invalid start")
	}
	n, e := strconv.Atoi(a[3])
	if e != nil || n < 1 || n > 100000 {
		return fmt.Errorf("invalid count")
	}
	topic := a[1]
	value := func(i int) string { return fmt.Sprintf("%08d", i) + strings.Repeat("a", 248) }
	switch a[0] {
	case "write":
		for i := start; i < start+n; {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			size := min(32, start+n-i)
			items := make([]string, size)
			for j := range items {
				items[j] = value(i + j)
			}
			q := makeBatch(items)
			q.Topic = topic
			q.ID = fmt.Sprintf("audit-%d-%d", i, size)
			r, e := checked(q)
			if e != nil {
				return e
			}
			if r.Offset != i {
				return fmt.Errorf("expected %d got %d", i, r.Offset)
			}
			i += size
		}
	case "check":
		for i := start; ; {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			r, e := checked(Request{Op: "get", Topic: topic, Offset: i})
			if e != nil {
				return e
			}
			if len(r.Records) == 0 {
				if i != start+n {
					return fmt.Errorf("unexpected end at %d", i)
				}
				break
			}
			for _, record := range r.Records {
				if i >= start+n || record.Value != value(i) {
					return fmt.Errorf("unexpected record at %d", i)
				}
				i++
			}
			if i != r.Offset {
				return fmt.Errorf("cursor mismatch")
			}
		}
	default:
		return fmt.Errorf("choose write or check")
	}
	fmt.Printf("PASS %s: %d ordered records starting at %d\n", a[0], n, start)
	return nil
}
func init() { commands["audit"] = audit }
