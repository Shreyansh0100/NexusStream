package main

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"syscall"
)

type point struct {
	Offset   int
	Position int64
}
type catalog struct {
	Topic             string
	Part, Start, Next int
	Points            []point
}

// Scan a stopped standalone journal read-only. In contrast to broker recovery,
// refuse torn tails: archival must never silently repair its source.
func scan(dir string) (*State, error) {
	lock, e := os.Open(filepath.Join(dir, "lock"))
	if e != nil {
		return nil, e
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_SH|syscall.LOCK_NB); e != nil {
		return nil, e
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return nil, e
	}
	state := fresh()
	seg := 0
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".seg" {
			continue
		}
		if entry.Name() != fmt.Sprintf("%012d.seg", seg) {
			return nil, fmt.Errorf("missing segment %d", seg)
		}
		f, e := os.Open(filepath.Join(dir, entry.Name()))
		if e != nil {
			return nil, e
		}
		for {
			b, e := readFrame(f)
			if e == io.EOF {
				break
			}
			if e != nil {
				f.Close()
				return nil, e
			}
			var q Request
			if e = json.Unmarshal(b, &q); e != nil {
				f.Close()
				return nil, e
			}
			state.apply(q)
		}
		f.Close()
		seg++
	}
	if seg == 0 {
		return nil, fmt.Errorf("no journal")
	}
	return state, nil
}
func archive(dir, dest string, q Request) error {
	s, e := scan(dir)
	if e != nil {
		return e
	}
	p := s.Topics[q.Topic]
	if q.Part < 0 || q.Part >= len(p) {
		return fmt.Errorf("unknown partition")
	}
	b := s.bounds(q)
	idx := catalog{Topic: q.Topic, Part: q.Part, Start: b.Start, Next: b.Next}
	out, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer out.Close()
	// Reserve a fixed header pointing to the trailing sparse index.
	if _, e = out.Write(make([]byte, 16)); e != nil {
		return e
	}
	pos := int64(16)
	for i, x := range p[q.Part] {
		if i%64 == 0 {
			idx.Points = append(idx.Points, point{b.Start + i, pos})
		}
		raw, e := json.Marshal(x)
		if e != nil {
			return e
		}
		n, e := out.Write(frame(raw))
		if e != nil {
			return e
		}
		pos += int64(n)
	}
	raw, e := json.Marshal(idx)
	if e != nil {
		return e
	}
	if len(raw) > maxFrame {
		return fmt.Errorf("index too large")
	}
	if _, e = out.Write(frame(raw)); e != nil {
		return e
	}
	h := make([]byte, 16)
	copy(h, "NSA1")
	order.PutUint64(h[4:], uint64(pos))
	order.PutUint32(h[12:], crc32.ChecksumIEEE(h[:12]))
	if _, e = out.WriteAt(h, 0); e != nil {
		return e
	}
	return out.Sync()
}
func lookup(path string, n int) (Request, error) {
	var q Request
	f, e := os.Open(path)
	if e != nil {
		return q, e
	}
	defer f.Close()
	var h [16]byte
	if _, e = io.ReadFull(f, h[:]); e != nil {
		return q, e
	}
	if string(h[:4]) != "NSA1" || order.Uint32(h[12:]) != crc32.ChecksumIEEE(h[:12]) {
		return q, fmt.Errorf("invalid archive header")
	}
	if _, e = f.Seek(int64(order.Uint64(h[4:])), 0); e != nil {
		return q, e
	}
	b, e := readFrame(f)
	if e != nil {
		return q, e
	}
	var idx catalog
	if e = json.Unmarshal(b, &idx); e != nil {
		return q, e
	}
	j := sort.Search(len(idx.Points), func(i int) bool { return idx.Points[i].Offset > n }) - 1
	if j < 0 || n >= idx.Next || n < idx.Start {
		return q, fmt.Errorf("outside [%d,%d)", idx.Start, idx.Next)
	}
	p := idx.Points[j]
	if p.Offset < 0 || n-p.Offset >= 64 {
		return q, fmt.Errorf("invalid index")
	}
	if _, e = f.Seek(p.Position, 0); e != nil {
		return q, e
	}
	for i := 0; i <= n-p.Offset; i++ {
		if b, e = readFrame(f); e != nil {
			return q, e
		}
	}
	e = json.Unmarshal(b, &q)
	return q, e
}
func init() {
	commands["archive"] = func(_ context.Context, a []string) error {
		if len(a) != 4 {
			return fmt.Errorf("archive JOURNAL_DIR TOPIC PART NEW_FILE")
		}
		p, e := strconv.Atoi(a[2])
		if e != nil {
			return e
		}
		return archive(a[0], a[3], Request{Topic: a[1], Part: p})
	}
	commands["lookup"] = func(_ context.Context, a []string) error {
		if len(a) != 2 {
			return fmt.Errorf("lookup FILE OFFSET")
		}
		i, e := strconv.Atoi(a[1])
		if e != nil {
			return e
		}
		q, e := lookup(a[0], i)
		if e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(q)
	}
}
