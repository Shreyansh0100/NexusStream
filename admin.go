package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var calls, denied atomic.Uint64

func credentials() (*tls.Config, error) {
	dir := os.Getenv("NS_TLS")
	if dir == "" {
		return nil, nil
	}
	cert, e := tls.LoadX509KeyPair(dir+"/cert.pem", dir+"/key.pem")
	if e != nil {
		return nil, e
	}
	ca, e := os.ReadFile(dir + "/ca.pem")
	if e != nil {
		return nil, e
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		return nil, fmt.Errorf("invalid CA")
	}
	return &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, RootCAs: pool, ClientCAs: pool, ClientAuth: tls.RequireAndVerifyClientCert}, nil
}
func bind(addr string) (net.Listener, error) {
	cfg, e := credentials()
	if e != nil {
		return nil, e
	}
	if cfg != nil {
		return tls.Listen("tcp", addr, cfg)
	}
	return net.Listen("tcp", addr)
}
func connect(addr string) (net.Conn, error) {
	cfg, e := credentials()
	if e != nil {
		return nil, e
	}
	d := &net.Dialer{Timeout: 2 * time.Second}
	if cfg != nil {
		return tls.DialWithDialer(d, "tcp", addr, cfg)
	}
	return d.Dial("tcp", addr)
}
func authorized(q Request, h Handler) Reply {
	calls.Add(1)
	if !allowed(q) {
		denied.Add(1)
		return fail("unauthorized")
	}
	q.Token = ""
	return measured(q, h)
}
func metrics(ctx context.Context) {
	addr := os.Getenv("NS_METRICS_PORT")
	if addr == "" {
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		writeMetrics(w)
		fmt.Fprintf(w, "nexus_requests_total %d\nnexus_denied_total %d\n", calls.Load(), denied.Load())
	})
	srv := &http.Server{Addr: net.JoinHostPort("127.0.0.1", addr), Handler: mux, ReadHeaderTimeout: 3 * time.Second}
	go func() { <-ctx.Done(); srv.Close() }()
	go func() {
		if e := srv.ListenAndServe(); e != http.ErrServerClosed {
			log.Println(e)
		}
	}()
}
