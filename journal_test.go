package main

import (
	"os"
	"testing"
)

func TestRecovery(t *testing.T) {
	d := t.TempDir()
	var got string
	load := func(b []byte) error { got += string(b); return nil }
	j, e := openJournal(d, 10, load)
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"abc", "def"} {
		if e = j.append([]byte(s)); e != nil {
			t.Fatal(e)
		}
	}
	j.file.Write([]byte{1, 2})
	j.file.Close()
	j, e = openJournal(d, 10, load)
	if e != nil || got != "abcdef" || j.segment != 1 {
		t.Fatal(e, got)
	}
	j.file.Close()
	os.WriteFile(j.path(), []byte{0, 0, 0, 1, 0, 0, 0, 0, 1}, 0600)
	if _, e = openJournal(d, 10, load); e == nil {
		t.Fatal("missed corruption")
	}
}
