package main

import "testing"

func TestPod(t *testing.T) {
	t.Setenv("NS_SERVICE", "ns")
	n, e := podNumber("ns-2")
	if e != nil || endpoint(n, true) != "ns-2.ns:7500" {
		t.Fatal(e)
	}
	if _, e = podNumber("ns-3"); e == nil {
		t.Fatal("ordinal")
	}
}
