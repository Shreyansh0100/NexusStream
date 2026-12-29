package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hashicorp/raft"
	bolt "github.com/hashicorp/raft-boltdb/v2"
	"io"
	"net"
	"os"
	"strconv"
	"sync"
	"time"
)

type machine struct {
	mu sync.Mutex
	s  *State
}

func (m *machine) Apply(l *raft.Log) interface{} {
	var q Request
	if e := json.Unmarshal(l.Data, &q); e != nil {
		return fail(e)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.s.apply(q)
}

type image []byte

func (i image) Persist(s raft.SnapshotSink) error {
	if _, e := s.Write(i); e != nil {
		s.Cancel()
		return e
	}
	return s.Close()
}
func (i image) Release() {}
func (m *machine) Snapshot() (raft.FSMSnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, e := json.Marshal(m.s)
	return image(b), e
}
func (m *machine) Restore(r io.ReadCloser) error {
	defer r.Close()
	s := *fresh()
	if e := json.NewDecoder(r).Decode(&s); e != nil {
		return e
	}
	// Rebuild derived metadata, including for older snapshots.
	s.LastInversion = map[string]int{}
	for name, parts := range s.Topics {
		for i, records := range parts {
			k := streamKey(Request{Topic: name, Part: i})
			for j := 1; j < len(records); j++ {
				if records[j].Time < records[j-1].Time {
					s.LastInversion[k] = s.Starts[k] + j
				}
			}
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.s = &s
	return nil
}
func endpoint(i int, peer bool) string {
	if svc := os.Getenv("NS_SERVICE"); svc != "" {
		port := "7400"
		if peer {
			port = "7500"
		}
		return net.JoinHostPort(fmt.Sprintf("%s-%d.%s", svc, i-1, svc), port)
	}
	port := 7400 + i
	if peer {
		port += 100
	}
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}
func init() { commands["node"] = node }
func node(ctx context.Context, a []string) error {
	if len(a) != 2 {
		return fmt.Errorf("node NUMBER DIRECTORY")
	}
	n, e := strconv.Atoi(a[0])
	if e != nil || n < 1 || n > 3 {
		return fmt.Errorf("choose node 1..3")
	}
	return serveGroup(ctx, n, a[1], -1)
}
func serveGroup(ctx context.Context, n int, dir string, part int) error {
	var e error
	addr := func(i int, peer bool) string {
		if part < 0 {
			return endpoint(i, peer)
		}
		return replicaAddr(part, i, peer)
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	tr, e := raft.NewTCPTransport(addr(n, true), nil, 4, 2*time.Second, os.Stderr)
	if e != nil {
		return e
	}
	defer tr.Close()
	db, e := bolt.NewBoltStore(dir + "/raft.db")
	if e != nil {
		return e
	}
	defer db.Close()
	snaps, e := raft.NewFileSnapshotStore(dir, 2, os.Stderr)
	if e != nil {
		return e
	}
	exists, e := raft.HasExistingState(db, db, snaps)
	if e != nil {
		return e
	}
	cfg := raft.DefaultConfig()
	cfg.LocalID = raft.ServerID(strconv.Itoa(n))
	cfg.LogLevel = "WARN"
	cfg.SnapshotThreshold = 256
	cfg.SnapshotInterval = 15 * time.Second
	m := &machine{s: fresh()}
	if part >= 0 {
		m.s.Topics["events"] = make([][]Request, partitions)
	}
	r, e := raft.NewRaft(cfg, m, db, db, snaps, tr)
	if e != nil {
		return e
	}
	defer func() { r.Shutdown().Error() }()
	if !exists && (part < 0 && n == 1 || part >= 0 && n == part+1) {
		var c raft.Configuration
		for i := 1; i <= 3; i++ {
			c.Servers = append(c.Servers, raft.Server{ID: raft.ServerID(strconv.Itoa(i)), Address: raft.ServerAddress(addr(i, true)), Suffrage: raft.Voter})
		}
		if e = r.BootstrapCluster(c).Error(); e != nil {
			return e
		}
	}
	return listen(ctx, addr(n, false), func(q Request) Reply {
		if part >= 0 {
			if e := validateShard(q, part); e != nil {
				return fail(e)
			}
		}
		_, id := r.LeaderWithID()
		leader := string(id)
		if q.Op == "health" {
			stats := r.Stats()
			info := map[string]any{}
			for k, v := range stats {
				info[k] = v
			}
			m.mu.Lock()
			info["partition"] = part
			info["topics"] = m.s.apply(Request{Op: "status"}).Info
			m.mu.Unlock()
			return Reply{Leader: leader, Info: info}
		}
		if r.State() != raft.Leader {
			return Reply{Error: "redirect", Leader: leader}
		}
		if readOnly(q.Op) {
			if e := r.VerifyLeader().Error(); e != nil {
				return fail(e)
			}
			if e := r.Barrier(3 * time.Second).Error(); e != nil {
				return fail(e)
			}
			m.mu.Lock()
			defer m.mu.Unlock()
			return m.s.apply(q)
		}
		b, _ := json.Marshal(q)
		f := r.Apply(b, 3*time.Second)
		if e := f.Error(); e != nil {
			return fail(e)
		}
		return f.Response().(Reply)
	})
}
