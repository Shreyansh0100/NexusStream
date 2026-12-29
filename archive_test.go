package main

import (
	"context"
	"os"
	"strconv"
	"testing"
)

func TestIndexedExport(t *testing.T) {
	dir := t.TempDir()
	h, stop, e := persistent(dir)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = scan(dir); e == nil {
		t.Fatal("read live journal")
	}
	for k := 0; k < 3; k++ {
		a := make([]string, 70)
		for j := range a {
			a[j] = strconv.Itoa(k*70 + j)
		}
		h(makeBatch(a))
	}
	q := Request{Op: "retain", Topic: "events", Count: 150}
	h(q)
	stop()
	path := dir + "/out.nsa"
	if e = archive(dir, path, q); e != nil {
		t.Fatal(e)
	}
	if archive(dir, path, q) == nil {
		t.Fatal("overwrote export")
	}
	for _, n := range []int{60, 123, 124, 187, 188, 209} {
		x, e := lookup(path, n)
		if e != nil || x.Value != strconv.Itoa(n) {
			t.Fatal(n, e, x)
		}
	}
	for _, n := range []int{59, 210} {
		if _, e := lookup(path, n); e == nil {
			t.Fatal(n)
		}
	}
	f, e := os.OpenFile(path, os.O_WRONLY, 0)
	if e != nil {
		t.Fatal(e)
	}
	f.WriteAt([]byte{0}, 24)
	f.Close()
	if _, e = lookup(path, 60); e == nil {
		t.Fatal("missed bad CRC")
	}
}
func TestArchiveRefusesDamagedSources(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	file := dir + "/export"
	if _, e := scan(dir); e == nil {
		t.Fatal("missing lock")
	}
	for _, args := range [][]string{{"lookup"}, {"archive"}, {"archive", dir, "events", "bad", file}, {"lookup", file, "invalid"}, {"lookup", file, "0"}, {"archive", dir, "events", "0", file}} {
		if run(ctx, args) == nil {
			t.Fatal(args)
		}
	}
	h, stop, e := persistent(dir)
	if e != nil {
		t.Fatal(e)
	}
	h(Request{Op: "put", Topic: "events", Value: "test"})
	stop()
	if e = run(ctx, []string{"archive", dir, "events", "0", file}); e != nil {
		t.Fatal(e)
	}
	if e = run(ctx, []string{"lookup", file, "0"}); e != nil {
		t.Fatal(e)
	}
	if archive(dir, file+"x", Request{Topic: "missing"}) == nil {
		t.Fatal("missing topic")
	}
	raw, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	for _, b := range [][]byte{raw[:5], raw[:16], raw[:len(raw)-2], make([]byte, 16)} {
		if e = os.WriteFile(file, b, 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = lookup(file, 0); e == nil {
			t.Fatal("accepted damaged archive")
		}
	}
	seg := dir + "/000000000000.seg"
	for _, b := range [][]byte{{0, 1}, frame([]byte("bogus"))} {
		if e = os.WriteFile(seg, b, 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = scan(dir); e == nil {
			t.Fatal("accepted damaged journal")
		}
	}
	if e = os.Rename(seg, dir+"/000000000001.seg"); e != nil {
		t.Fatal(e)
	}
	if _, e = scan(dir); e == nil {
		t.Fatal("missed gap")
	}
}
