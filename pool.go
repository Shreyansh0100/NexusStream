package main

import (
	"net"
	"sync"
	"time"
)

type idle struct {
	conn  net.Conn
	since time.Time
}
type pool chan idle

var pools sync.Map

func poolFor(addr string) pool {
	if p, ok := pools.Load(addr); ok {
		return p.(pool)
	}
	p, _ := pools.LoadOrStore(addr, make(pool, 12))
	return p.(pool)
}
func (p pool) borrow(addr string) (net.Conn, error) {
	for {
		select {
		case x := <-p:
			if time.Since(x.since) < 5*time.Second {
				return x.conn, nil
			}
			x.conn.Close()
		default:
			return connect(addr)
		}
	}
}
func (p pool) release(c net.Conn) {
	select {
	case p <- idle{c, time.Now()}:
	default:
		c.Close()
	}
}
