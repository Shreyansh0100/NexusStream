package main

import "sort"

// Membership changes only on replicated heartbeats. Never read wall time
// from the state machine, otherwise replicas could disagree on expiry.
type Lease struct {
	Members map[string]int64
	Epoch   int
}

func (l *Lease) owner(part int) string {
	ids := make([]string, 0, len(l.Members))
	for id := range l.Members {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids[part%len(ids)]
}
func init() {
	extensions["heartbeat"] = func(s *State, q Request) Reply {
		p := s.Topics[q.Topic]
		if p == nil || !valid.MatchString(q.Group) || !valid.MatchString(q.Member) {
			return fail("invalid heartbeat")
		}
		k := q.Topic + "/" + q.Group
		l := s.Leases[k]
		if l == nil {
			l = &Lease{Members: map[string]int64{}}
			s.Leases[k] = l
		}
		for id, until := range l.Members {
			if until <= q.Time {
				delete(l.Members, id)
				l.Epoch++
			}
		}
		if _, ok := l.Members[q.Member]; !ok {
			l.Epoch++
		}
		l.Members[q.Member] = q.Time + 15000
		var parts []int
		for i := range p {
			if l.owner(i) == q.Member {
				parts = append(parts, i)
			}
		}
		return Reply{Info: map[string]any{"epoch": l.Epoch, "partitions": parts}}
	}
}
