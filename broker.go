package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"syscall"
	"time"
)

type Request struct {
	Member                                  string
	Epoch                                   int
	Op, Topic, Key, Value, Group, ID, Token string
	Part, Offset, Count                     int
	Time                                    int64
}
type Reply struct {
	Error, Leader string
	Part, Offset  int
	Records       []Request
	Info          any
}

func fail(e any) Reply { return Reply{Error: fmt.Sprint(e)} }

type State struct {
	LastInversion  map[string]int
	Digests        map[string][32]byte
	Starts, Limits map[string]int
	Leases         map[string]*Lease
	Topics         map[string][][]Request
	Offsets        map[string]int
	Seen           map[string]Reply
}

func fresh() *State {
	return &State{
		LastInversion: map[string]int{}, Digests: map[string][32]byte{},
		Starts: map[string]int{}, Limits: map[string]int{}, Leases: map[string]*Lease{},
		Topics:  map[string][][]Request{"events": make([][]Request, 1)},
		Offsets: map[string]int{}, Seen: map[string]Reply{},
	}
}

type Handler func(Request) Reply

var extensions = map[string]func(*State, Request) Reply{}

func (s *State) applyRaw(q Request) Reply {
	if f := extensions[q.Op]; f != nil {
		return f(s, q)
	}
	p := s.Topics[q.Topic]
	if q.Op == "put" && q.Key != "" && len(p) > 0 {
		q.Part = partition(q.Key, len(p))
	}
	if q.Part < 0 || q.Part >= len(p) {
		return fail("unknown topic or partition")
	}
	a := p[q.Part]
	switch q.Op {
	case "put":
		r := Reply{Part: q.Part, Offset: s.bounds(q).Next}
		s.trackTime(q)
		p[q.Part] = append(a, q)
		s.trim(q)
		return r
	case "get":
		base := s.bounds(q).Start
		if q.Offset < base {
			return Reply{Error: fmt.Sprintf("offset expired; earliest=%d", base), Offset: base}
		}
		q.Offset -= base
		if q.Offset < 0 || q.Offset > len(a) {
			return fail("invalid offset")
		}
		end := q.Offset
		size := 0
		for end < len(a) && end-q.Offset < 100 {
			b, _ := json.Marshal(a[end])
			if size+len(b) > maxFrame-1024 {
				break
			}
			size += len(b) + 1
			end++
		}
		return Reply{Part: q.Part, Offset: base + end, Records: append([]Request(nil), a[q.Offset:end]...)}
	}
	return fail("unknown operation")
}
func persistent(dir string) (Handler, func(), error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, nil, e
	}
	lock, e := os.OpenFile(dir+"/lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, nil, e
	}
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		lock.Close()
		return nil, nil, e
	}
	s := fresh()
	j, e := openJournal(dir, 8<<20, func(b []byte) error {
		var q Request
		if e := json.Unmarshal(b, &q); e != nil {
			return e
		}
		s.apply(q)
		return nil
	})
	if e != nil {
		lock.Close()
		return nil, nil, e
	}
	var mu sync.Mutex
	return func(q Request) Reply {
		mu.Lock()
		defer mu.Unlock()
		if !readOnly(q.Op) {
			b, _ := json.Marshal(q)
			if e := j.append(b); e != nil {
				return fail(e)
			}
		}
		return s.apply(q)
	}, func() { j.file.Close(); lock.Close() }, nil
}
func listen(ctx context.Context, addr string, h Handler) error {
	l, e := bind(addr)
	if e != nil {
		return e
	}
	defer l.Close()
	log.Println("listening", l.Addr())
	metrics(ctx)
	go func() { <-ctx.Done(); l.Close() }()
	slots := make(chan struct{}, 128)
	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		c, e := l.Accept()
		if e != nil {
			if ctx.Err() != nil {
				return nil
			}
			return e
		}
		select {
		case slots <- struct{}{}:
		default:
			c.Close()
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			defer c.Close()
			stop := context.AfterFunc(ctx, func() { c.Close() })
			defer stop()
			for {
				c.SetDeadline(time.Now().Add(10 * time.Second))
				b, e := readFrame(c)
				if e != nil {
					return
				}
				var q Request
				var r Reply
				if e = json.Unmarshal(b, &q); e != nil || len(b) > maxFrame/2 {
					r = fail("invalid or oversized request")
				} else {
					q.Time = time.Now().UnixMilli()
					r = authorized(q, h)
				}
				b, _ = json.Marshal(r)
				if len(b) > maxFrame {
					b, _ = json.Marshal(fail("response too large"))
				}
				if _, e := c.Write(frame(b)); e != nil {
					return
				}
			}
		}()
	}
}
func address() string {
	if a := os.Getenv("NS_ADDR"); a != "" {
		return a
	}
	return "127.0.0.1:7400"
}
func call(addr string, q Request) (Reply, error) {
	q = encodeRequest(q)
	q.Token = os.Getenv("NS_TOKEN")
	pool := poolFor(addr)
	c, e := pool.borrow(addr)
	if e != nil {
		return Reply{}, e
	}
	reuse := false
	defer func() {
		if reuse {
			pool.release(c)
		} else {
			c.Close()
		}
	}()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	b, e := json.Marshal(q)
	if e != nil {
		return Reply{}, e
	}
	if _, e = c.Write(frame(b)); e != nil {
		return Reply{}, e
	}
	b, e = readFrame(c)
	if e != nil {
		return Reply{}, e
	}
	var r Reply
	e = json.Unmarshal(b, &r)
	reuse = e == nil
	return r, e
}

var send = func(q Request) (Reply, error) { return call(address(), q) }

func display(q Request) error {
	r, e := send(q)
	if e != nil {
		return e
	}
	if r.Error != "" {
		return fmt.Errorf("%s", r.Error)
	}
	return json.NewEncoder(os.Stdout).Encode(r)
}
func init() {
	commands["serve"] = func(ctx context.Context, a []string) error {
		d := "data"
		if len(a) > 0 {
			d = a[0]
		}
		h, close, e := persistent(d)
		if e != nil {
			return e
		}
		defer close()
		return listen(ctx, address(), h)
	}
	commands["request"] = func(_ context.Context, a []string) error {
		var q Request
		if len(a) != 1 {
			return fmt.Errorf("request 'JSON'")
		}
		if e := json.Unmarshal([]byte(a[0]), &q); e != nil {
			return e
		}
		return display(q)
	}
	commands["put"] = func(_ context.Context, a []string) error {
		if len(a) != 1 {
			return fmt.Errorf("put VALUE")
		}
		return display(Request{Op: "put", Topic: "events", Value: a[0]})
	}
	commands["get"] = func(_ context.Context, a []string) error { return display(Request{Op: "get", Topic: "events"}) }
}
