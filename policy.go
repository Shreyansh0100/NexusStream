package main

import (
	"crypto/subtle"
	"fmt"
	"io"
	"os"
	"sync/atomic"
	"time"
)

var inFlight, completed, errorsTotal, latencyMicros atomic.Int64

func matches(token, secret string) bool {
	return secret != "" && subtle.ConstantTimeCompare([]byte(token), []byte(secret)) == 1
}
func allowed(q Request) bool {
	admin, reader, producer := os.Getenv("NS_TOKEN"), os.Getenv("NS_READER"), os.Getenv("NS_PRODUCER")
	if admin == "" && reader == "" && producer == "" {
		return true
	}
	if matches(q.Token, admin) {
		return true
	}
	if matches(q.Token, reader) {
		return readOnly(q.Op) || q.Op == "heartbeat" || q.Op == "commit"
	}
	if matches(q.Token, producer) {
		switch q.Op {
		case "health", "put", "batch", "gzip":
			return true
		}
	}
	return false
}
func measured(q Request, h Handler) (r Reply) {
	start := time.Now()
	inFlight.Add(1)
	defer func() {
		inFlight.Add(-1)
		completed.Add(1)
		latencyMicros.Add(time.Since(start).Microseconds())
		if r.Error != "" {
			errorsTotal.Add(1)
		}
	}()
	return h(q)
}
func writeMetrics(w io.Writer) {
	fmt.Fprintf(w, "nexus_inflight %d\nnexus_completed_total %d\nnexus_errors_total %d\nnexus_duration_seconds_sum %.6f\nnexus_duration_seconds_count %d\n", inFlight.Load(), completed.Load(), errorsTotal.Load(), float64(latencyMicros.Load())/1e6, completed.Load())
}
