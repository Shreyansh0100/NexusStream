package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// StatefulSet identity maps zero-based pod ordinals to one-based Raft IDs.
func podNumber(name string) (int, error) {
	i := strings.LastIndex(name, "-")
	n, e := strconv.Atoi(name[i+1:])
	if e != nil || i < 1 || n < 0 || n > 2 {
		return 0, fmt.Errorf("expected pod ordinal 0..2")
	}
	return n + 1, nil
}
func init() {
	commands["pod"] = func(ctx context.Context, _ []string) error {
		n, e := podNumber(os.Getenv("HOSTNAME"))
		if e != nil {
			return e
		}
		if os.Getenv("NS_SERVICE") == "" || os.Getenv("NS_TOKEN") == "" {
			return fmt.Errorf("service and token required")
		}
		return node(ctx, []string{strconv.Itoa(n), "/data"})
	}
}
