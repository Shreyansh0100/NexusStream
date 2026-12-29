package main

import (
	"bytes"
	"testing"
)

func BenchmarkEncode(b *testing.B) {
	p := bytes.Repeat([]byte("a"), 1024)
	b.SetBytes(1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = frame(p)
	}
}
func FuzzFrame(f *testing.F) {
	f.Add(frame([]byte("hello")))
	f.Add([]byte("x"))
	f.Fuzz(func(t *testing.T, b []byte) {
		p, e := readFrame(bytes.NewReader(b))
		if e == nil && !bytes.HasPrefix(b, frame(p)) {
			t.Fatal("round trip failed")
		}
	})
}
