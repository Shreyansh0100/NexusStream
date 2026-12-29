package main

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

func init() {
	commands["bench"] = func(ctx context.Context, a []string) error {
		if len(a) < 1 || len(a) > 2 {
			return fmt.Errorf("bench RECORDS [BATCH_SIZE]")
		}
		n, e := strconv.Atoi(a[0])
		if e != nil || n < 1 || n > 100000 {
			return fmt.Errorf("use 1..100000 records")
		}
		size := 1
		if len(a) == 2 {
			size, e = strconv.Atoi(a[1])
			if e != nil || size < 1 || size > 128 {
				return fmt.Errorf("batch size 1..128")
			}
		}
		times := make([]time.Duration, n)
		var wg sync.WaitGroup
		var once sync.Once
		var first error
		start := time.Now()
		for w := 0; w < 8; w++ {
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				for i := w * size; i < n; i += 8 * size {
					if ctx.Err() != nil {
						return
					}
					t := time.Now()
					count := min(size, n-i)
					q := Request{Op: "put", Topic: "events", Value: strings.Repeat("x", 256)}
					if size > 1 {
						items := make([]string, count)
						for j := range items {
							items[j] = q.Value
						}
						q = makeBatch(items)
					}
					_, err := checked(q)
					if err != nil {
						once.Do(func() { first = err })
						return
					}
					lat := time.Since(t)
					for j := 0; j < count; j++ {
						times[i+j] = lat
					}
				}
			}(w)
		}
		wg.Wait()
		elapsed := time.Since(start)
		if first != nil {
			return first
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
		fmt.Printf("%d acknowledged writes | 256 B | 8 workers | batch %d | %.1f/s | p50 %s | p99 %s\n", n, size, float64(n)/elapsed.Seconds(), times[(n-1)/2], times[(99*n-1)/100])
		return nil
	}
}
