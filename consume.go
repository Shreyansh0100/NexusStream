package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

// Drain a bounded number of pages for one unmanaged consumer group.
// Checkpoint only after the entire page has been written. A crash can replay it.
func drain(ctx context.Context, q Request, pages int, out io.Writer) error {
	enc := json.NewEncoder(out)
	for page := 0; page < pages; page++ {
		if e := ctx.Err(); e != nil {
			return e
		}
		q.Op = "poll"
		r, e := checked(q)
		if e != nil {
			return e
		}
		if len(r.Records) == 0 {
			return nil
		}
		for i, x := range r.Records {
			if e = ctx.Err(); e != nil {
				return e
			}
			if e = enc.Encode(map[string]any{"offset": r.Offset - len(r.Records) + i, "key": x.Key, "value": x.Value}); e != nil {
				return e
			}
		}
		q.Op = "commit"
		q.Offset = r.Offset
		if _, e = checked(q); e != nil {
			return e
		}
	}
	return nil
}
func init() {
	commands["consume"] = func(ctx context.Context, a []string) error {
		if len(a) != 4 {
			return fmt.Errorf("consume TOPIC PART GROUP MAX_PAGES")
		}
		p, e := strconv.Atoi(a[1])
		if e != nil || p < 0 {
			return fmt.Errorf("invalid partition")
		}
		n, e := strconv.Atoi(a[3])
		if e != nil || n < 1 || n > 1000 {
			return fmt.Errorf("pages must be 1..1000")
		}
		return drain(ctx, Request{Topic: a[0], Part: p, Group: a[2]}, n, os.Stdout)
	}
}
