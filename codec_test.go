package main

import (
	"strings"
	"testing"
)

func TestCompressedReplay(t *testing.T) {
	s := fresh()
	q := makeBatch([]string{strings.Repeat("x", 1024), "y"})
	q.ID = "one"
	z := compressValues(q)
	if z.Op != "gzip" || s.apply(z).Error != "" || s.apply(q).Error != "" || len(s.Topics["events"][0]) != 2 {
		t.Fatal("retry was not idempotent")
	}
	q.Value = "[]"
	if s.apply(q).Error == "" {
		t.Fatal("ID conflict accepted")
	}
	z.Value = "no"
	if s.apply(z).Error == "" {
		t.Fatal("invalid gzip accepted")
	}
}
