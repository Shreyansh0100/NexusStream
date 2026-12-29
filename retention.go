package main

import (
	"fmt"
	"sort"
)

type Bounds struct{ Start, Next, Limit int }

func streamKey(q Request) string { return fmt.Sprintf("%s/%d", q.Topic, q.Part) }
func (s *State) bounds(q Request) Bounds {
	k := streamKey(q)
	start := s.Starts[k]
	return Bounds{start, start + len(s.Topics[q.Topic][q.Part]), s.Limits[k]}
}

// Reads copy the result page under lock. Release expired payloads before slicing.
func (s *State) trim(q Request) {
	b := s.bounds(q)
	if b.Limit <= 0 || b.Next-b.Start <= b.Limit {
		return
	}
	p := s.Topics[q.Topic]
	cut := len(p[q.Part]) - b.Limit
	clear(p[q.Part][:cut])
	p[q.Part] = p[q.Part][cut:]
	if cap(p[q.Part]) > 4*b.Limit {
		p[q.Part] = append([]Request(nil), p[q.Part]...)
	}
	s.Starts[streamKey(q)] += cut
}
func init() {
	for _, op := range []string{"retain", "bounds", "seek"} {
		extensions[op] = func(s *State, q Request) Reply {
			p := s.Topics[q.Topic]
			if q.Part < 0 || q.Part >= len(p) {
				return fail("unknown partition")
			}
			if q.Op == "retain" {
				if q.Count < 0 {
					return fail("negative limit")
				}
				s.Limits[streamKey(q)] = q.Count
				s.trim(q)
			}
			b := s.bounds(q)
			if q.Op == "seek" {
				// Broker timestamps may regress across elections. Check monotonicity before binary search.
				a := p[q.Part]
				i := 0
				target := int64(q.Offset)
				if s.LastInversion[streamKey(q)] <= b.Start {
					i = sort.Search(len(a), func(i int) bool { return a[i].Time >= target })
				} else {
					for i < len(a) && a[i].Time < target {
						i++
					}
				}
				return Reply{Offset: b.Start + i, Info: b}
			}
			return Reply{Offset: b.Start, Info: b}
		}
	}
}

// Store the absolute offset of the last timestamp that went backwards.
// Once retention drops the preceding record, the retained suffix is sorted.
func (s *State) trackTime(q Request) {
	a := s.Topics[q.Topic][q.Part]
	if len(a) > 0 && q.Time < a[len(a)-1].Time {
		s.LastInversion[streamKey(q)] = s.bounds(q).Next
	}
}
