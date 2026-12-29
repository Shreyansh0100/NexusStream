package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Compression applies to the batch body. Tokens stay outside the compressed data.
func compressValues(q Request) Request {
	var buf bytes.Buffer
	z, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	z.Write([]byte(q.Value))
	z.Close()
	body := base64.StdEncoding.EncodeToString(buf.Bytes())
	if len(body) < len(q.Value) && len(q.Value) <= maxFrame/2 {
		q.Op = "gzip"
		q.Value = body
	}
	return q
}
func unpack(q Request) (Request, error) {
	raw, e := base64.StdEncoding.DecodeString(q.Value)
	if e != nil {
		return q, e
	}
	z, e := gzip.NewReader(bytes.NewReader(raw))
	if e != nil {
		return q, e
	}
	defer z.Close()
	b, e := io.ReadAll(io.LimitReader(z, maxFrame/2+1))
	if e != nil {
		return q, e
	}
	if len(b) > maxFrame/2 {
		return q, fmt.Errorf("expanded batch too large")
	}
	q.Op = "batch"
	q.Value = string(b)
	return q, nil
}
func (s *State) write(q Request) Reply {
	if q.Op == "gzip" {
		var e error
		q, e = unpack(q)
		if e != nil {
			return fail(e)
		}
	}
	if q.ID == "" {
		return s.applyRaw(q)
	}
	if !valid.MatchString(q.ID) || !valid.MatchString(q.Topic) {
		return fail("invalid topic or ID")
	}
	k := q.Topic + "/" + q.ID
	identity, _ := json.Marshal([]any{q.Op, q.Part, q.Key, q.Value})
	sum := sha256.Sum256(identity)
	if r, ok := s.Seen[k]; ok {
		if s.Digests[k] != sum {
			return fail("ID already used for different content")
		}
		return r
	}
	r := s.applyRaw(q)
	if r.Error == "" {
		s.Seen[k] = r
		s.Digests[k] = sum
	}
	return r
}
func (s *State) apply(q Request) Reply {
	switch q.Op {
	case "put", "batch", "gzip":
		return s.write(q)
	}
	return s.applyRaw(q)
}
func encodeRequest(q Request) Request {
	if q.Op == "batch" && os.Getenv("NS_GZIP") == "1" {
		return compressValues(q)
	}
	return q
}
