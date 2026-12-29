package main

import (
	"context"
	"net"
	"os"
	"strconv"
	"sync"
	"testing"
)

func TestShardBoundaries(t *testing.T) {
	ctx := context.Background()
	for _, a := range [][]string{{"replica"}, {"replica", "-1", "1", "d"}, {"replica", "0", "4", "d"}, {"shard"}, {"shard", "bad"}, {"shard", `{"Op":"get","Part":8}`}, {"shard", `{"Op":"create"}`}} {
		if run(ctx, a) == nil {
			t.Fatal(a)
		}
	}
	q := Request{Topic: "events", Op: "put", Key: "customer42"}
	q.Part = (partition(q.Key, 3) + 1) % 3
	if validateShard(q, q.Part) == nil || validateShard(q, 3) == nil {
		t.Fatal("wrong route allowed")
	}
}

func TestLiveShards(t *testing.T) {
	if os.Getenv("NS_INTEGRATION") != "1" {
		t.Skip("needs exclusive replica ports")
	}
	cleanTest(t)
	var sockets []net.Listener
	for p := 0; p < partitions; p++ {
		for i := 1; i <= 3; i++ {
			for _, peer := range []bool{false, true} {
				l, e := net.Listen("tcp", replicaAddr(p, i, peer))
				if e != nil {
					t.Fatal(e)
				}
				sockets = append(sockets, l)
			}
		}
	}
	for _, l := range sockets {
		l.Close()
	}
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	var w sync.WaitGroup
	defer func() {
		cancel()
		w.Wait()
		for i := range leaders {
			leaders[i].Store(0)
		}
	}()
	for p := 0; p < partitions; p++ {
		for i := 1; i <= 3; i++ {
			w.Add(1)
			go func() {
				defer w.Done()
				if e := replica(ctx, []string{strconv.Itoa(p), strconv.Itoa(i), root}); e != nil {
					t.Error(e)
				}
			}()
		}
	}
	for p := 0; p < partitions; p++ {
		values := []string{"before-" + strconv.Itoa(p), "during-election", "during-quorum-loss"}
		if p == 0 {
			values = []string{"before-0", "replacement", "recovered"}
		}
		q := makeBatch(values)
		q.ID = "same-id"
		q.Part = p
		for j := 0; j < 2; j++ {
			r, e := shardCall(q)
			if e != nil || r.Error != "" || r.Offset != 0 {
				t.Fatal(r, e)
			}
		}
	}
	if e := run(ctx, []string{"shardcheck"}); e != nil {
		t.Fatal(e)
	}
	assertStudio(t, "split", 3)
	if e := run(ctx, []string{"topology"}); e != nil {
		t.Fatal(e)
	}
	if e := run(ctx, []string{"shard", `{"Op":"get","Part":1}`}); e != nil {
		t.Fatal(e)
	}
	key := "abc"
	p := partition(key, 3)
	leaders[p].Store(leaders[p].Load()%3 + 1)
	r, e := shardCall(Request{Op: "put", Topic: "events", Key: key, Value: "routed"})
	if e != nil || r.Error != "" || r.Part != p || r.Offset != 3 {
		t.Fatal(e, r)
	}
}
