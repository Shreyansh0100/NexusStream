package main

import (
	"fmt"
	"hash/fnv"
	"regexp"
)

var valid = regexp.MustCompile("^[a-zA-Z0-9_.-]{1,64}$")

func init() {
	extensions["create"] = func(s *State, q Request) Reply {
		if !valid.MatchString(q.Topic) || q.Count < 1 || q.Count > 256 || s.Topics[q.Topic] != nil {
			return fail("invalid or existing topic")
		}
		s.Topics[q.Topic] = make([][]Request, q.Count)
		return Reply{}
	}
	extensions["status"] = func(s *State, q Request) Reply {
		info := map[string][]int{}
		for name, p := range s.Topics {
			for _, a := range p {
				info[name] = append(info[name], len(a))
			}
		}
		return Reply{Info: info}
	}
	for _, op := range []string{"commit", "poll", "lag"} {
		extensions[op] = group
	}
}
func group(s *State, q Request) Reply {
	p := s.Topics[q.Topic]
	if !valid.MatchString(q.Group) || q.Part < 0 || q.Part >= len(p) {
		return fail("invalid group or partition")
	}
	if l := s.Leases[q.Topic+"/"+q.Group]; l != nil && q.Op != "lag" {
		if q.Epoch != l.Epoch || l.Members[q.Member] <= q.Time || l.owner(q.Part) != q.Member {
			return fail("refresh heartbeat and assignment")
		}
	}
	k := fmt.Sprintf("%s/%s/%d", q.Topic, q.Group, q.Part)
	b := s.bounds(q)
	n, ok := s.Offsets[k]
	if !ok {
		n = b.Start
	}
	switch q.Op {
	case "commit":
		if q.Offset < max(n, b.Start) || q.Offset > b.Next {
			return fail("invalid next offset")
		}
		s.Offsets[k] = q.Offset
		return Reply{Offset: q.Offset}
	case "lag":
		return Reply{Offset: n, Info: b.Next - max(n, b.Start)}
	default:
		q.Offset = n
		q.Op = "get"
		return s.apply(q)
	}
}
func partition(key string, n int) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() % uint32(n))
}
