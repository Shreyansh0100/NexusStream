package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRoles(t *testing.T) {
	t.Setenv("NS_TOKEN", "root")
	t.Setenv("NS_READER", "r")
	t.Setenv("NS_PRODUCER", "p")
	for _, v := range []struct {
		token, op string
		ok        bool
	}{{"r", "retain", false}, {"r", "get", true}, {"r", "put", false}, {"p", "get", false}, {"p", "batch", true}, {"root", "create", true}, {"", "get", false}} {
		if allowed(Request{Token: v.token, Op: v.op}) != v.ok {
			t.Fatal(v)
		}
	}
	var w bytes.Buffer
	writeMetrics(&w)
	if !strings.Contains(w.String(), "nexus_completed_total") {
		t.Fatal(w.String())
	}
}
