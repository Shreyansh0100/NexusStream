package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sort"
)

const maxFrame = 1 << 20

var order = binary.BigEndian

func frame(b []byte) []byte {
	h := make([]byte, 8)
	order.PutUint32(h, uint32(len(b)))
	order.PutUint32(h[4:], crc32.ChecksumIEEE(b))
	return append(h, b...)
}
func readFrame(r io.Reader) ([]byte, error) {
	var h [8]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return nil, e
	}
	n := order.Uint32(h[:])
	if n == 0 || n > maxFrame {
		return nil, fmt.Errorf("invalid size %d", n)
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		if e == io.EOF {
			e = io.ErrUnexpectedEOF
		}
		return nil, e
	}
	if crc32.ChecksumIEEE(b) != order.Uint32(h[4:]) {
		return nil, fmt.Errorf("CRC mismatch")
	}
	return b, nil
}

// Journal has one writer. Only a partial final frame is safe to discard.
type Journal struct {
	dir         string
	file        *os.File
	size, limit int64
	segment     int
	failed      error
}

func openJournal(dir string, limit int64, replay func([]byte) error) (*Journal, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	files, e := filepath.Glob(filepath.Join(dir, "*.seg"))
	if e != nil {
		return nil, e
	}
	sort.Strings(files)
	j := &Journal{dir: dir, limit: limit}
	if len(files) == 0 {
		return j, j.rotate()
	}
	for i, path := range files {
		j.segment = i
		if path != j.path() {
			return nil, fmt.Errorf("missing segment %d", i)
		}
		f, e := os.OpenFile(path, os.O_RDWR, 0600)
		if e != nil {
			return nil, e
		}
		j.file = f
		j.size = 0
		for {
			b, e := readFrame(f)
			if e == io.EOF {
				break
			}
			if e == io.ErrUnexpectedEOF && i == len(files)-1 {
				if e = f.Truncate(j.size); e == nil {
					_, e = f.Seek(j.size, 0)
				}
				if e == nil {
					break
				}
			}
			if e == nil {
				e = replay(b)
			}
			if e != nil {
				f.Close()
				return nil, fmt.Errorf("%s at %d: %w", path, j.size, e)
			}
			j.size += int64(len(b) + 8)
		}
		if i < len(files)-1 {
			f.Close()
		}
	}
	return j, nil
}
func (j *Journal) path() string { return filepath.Join(j.dir, fmt.Sprintf("%012d.seg", j.segment)) }
func (j *Journal) rotate() error {
	if j.file != nil {
		if e := j.file.Close(); e != nil {
			return e
		}
		j.segment++
	}
	f, e := os.OpenFile(j.path(), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	j.file = f
	j.size = 0
	d, e := os.Open(j.dir)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
func (j *Journal) append(b []byte) error {
	if j.failed != nil {
		return j.failed
	}
	if len(b) == 0 || len(b) > maxFrame {
		return fmt.Errorf("invalid size")
	}
	if j.size > 0 && j.size+int64(len(b)+8) > j.limit {
		if j.failed = j.rotate(); j.failed != nil {
			return j.failed
		}
	}
	n, e := j.file.Write(frame(b))
	j.size += int64(n)
	if e == nil {
		e = j.file.Sync()
	}
	j.failed = e
	return e
}
