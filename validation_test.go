package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMutualTLS(t *testing.T) {
	cleanTest(t)
	dir := t.TempDir()
	t.Setenv("NS_TLS", dir)
	if _, e := credentials(); e == nil {
		t.Fatal("missing certificate")
	}
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, e := x509.CreateCertificate(rand.Reader, ca, ca, pub, key)
	if e != nil {
		t.Fatal(e)
	}
	write := func(name, kind string, data []byte) {
		if e := os.WriteFile(dir+"/"+name+".pem", pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: data}), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("ca", "CERTIFICATE", der)
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), NotBefore: ca.NotBefore, NotAfter: ca.NotAfter, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth}}
	cert, e := x509.CreateCertificate(rand.Reader, leaf, ca, pub, key)
	if e != nil {
		t.Fatal(e)
	}
	write("cert", "CERTIFICATE", cert)
	raw, e := x509.MarshalPKCS8PrivateKey(key)
	if e != nil {
		t.Fatal(e)
	}
	write("key", "PRIVATE KEY", raw)
	l, e := bind("127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	done := make(chan error, 1)
	go func() {
		c, e := l.Accept()
		if e == nil {
			defer c.Close()
			c.SetDeadline(time.Now().Add(3 * time.Second))
			_, e = c.Write([]byte{7})
		}
		done <- e
	}()
	c, e := connect(l.Addr().String())
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	var b [1]byte
	if _, e = c.Read(b[:]); e != nil || b[0] != 7 {
		t.Fatal(e)
	}
	if e = <-done; e != nil {
		t.Fatal(e)
	}
}
func TestMetricsEndpoint(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	addr := l.Addr().String()
	l.Close()
	_, port, _ := net.SplitHostPort(addr)
	t.Setenv("NS_METRICS_PORT", port)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	metrics(ctx)
	for i := 0; i < 100; i++ {
		r, e := http.Get("http://" + addr + "/metrics")
		if e != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		defer r.Body.Close()
		b, e := io.ReadAll(r.Body)
		if e != nil || !bytes.Contains(b, []byte("nexus_inflight")) {
			t.Fatal(e)
		}
		return
	}
	t.Fatal("metrics unreachable")
}

type sink struct {
	bytes.Buffer
	closed, cancelled, broken bool
}

func (s *sink) ID() string    { return "test" }
func (s *sink) Cancel() error { s.cancelled = true; return nil }
func (s *sink) Close() error  { s.closed = true; return nil }
func (s *sink) Write(p []byte) (int, error) {
	if s.broken {
		return 0, errors.New("disk full")
	}
	return s.Buffer.Write(p)
}
func TestSnapshotFailure(t *testing.T) {
	x := image("ok")
	b := &sink{broken: true}
	if x.Persist(b) == nil || !b.cancelled {
		t.Fatal("not cancelled")
	}
	b = &sink{}
	if x.Persist(b) != nil || !b.closed || b.String() != "ok" {
		t.Fatal("snapshot")
	}
}
func TestCLIValidation(t *testing.T) {
	cleanTest(t)
	ctx := context.Background()
	for _, s := range []string{"audit", "audit write t a 3", "audit check t 0 0", "audit bad t 1 1", "batch", "bench", "bench -1", "bench 20 200", "process", "process topic bad g", "put", "request", "request invalid", "tail", "tail topic a", "node", "node 9 x"} {
		if run(ctx, strings.Fields(s)) == nil {
			t.Fatal(s)
		}
	}
	old := send
	defer func() { send = old }()
	s := fresh()
	s.apply(Request{Op: "put", Topic: "events", Value: "xyz"})
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	send = func(q Request) (Reply, error) {
		if q.Op == "get" {
			cancel()
		}
		return s.apply(q), nil
	}
	if e := run(ctx, []string{"tail", "events", "0"}); e != nil {
		t.Fatal(e)
	}
}
