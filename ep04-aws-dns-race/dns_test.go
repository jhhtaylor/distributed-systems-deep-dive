package dnsrace

import (
	"errors"
	"fmt"
	"testing"
)

const keep = 3

func plan(gen int) Plan {
	return Plan{Gen: gen, IPs: []string{fmt.Sprintf("10.0.%d.1", gen), fmt.Sprintf("10.0.%d.2", gen)}}
}

// race sets up the night of the outage: A checks plan 2 against live plan 1,
// and before A writes, the Planner moves on to plan 10 and B applies it. A
// then writes, and B cleans up afterwards.
func race(t *testing.T, safe bool) *Store {
	t.Helper()
	s := NewStore(plan(1))
	for g := 2; g <= 10; g++ {
		s.Add(plan(g))
	}
	b := &Enactor{Name: "B", Store: s, Safe: safe}
	a := &Enactor{Name: "A", Store: s, Safe: safe, BeforeWrite: func() {
		if _, err := b.Apply(plan(10)); err != nil {
			t.Fatal(err)
		}
	}}

	if _, err := a.Apply(plan(2)); err != nil {
		t.Fatal(err)
	}
	b.CleanUp(plan(10), keep)
	return s
}

func TestUnsafeEnactorsLeaveTheEndpointEmpty(t *testing.T) {
	s := race(t, false)

	if ips := s.Resolve(); len(ips) != 0 {
		t.Fatalf("resolved %v; want no addresses", ips)
	}
	c := &Enactor{Name: "C", Store: s}
	s.Add(plan(11))
	if _, err := c.Apply(plan(11)); !errors.Is(err, ErrInconsistent) {
		t.Fatalf("got %v; want ErrInconsistent, so no Enactor can repair it", err)
	}
}

func TestSafeEnactorsRefuseTheStaleWrite(t *testing.T) {
	s := race(t, true)

	gen, err := s.LiveGen()
	if err != nil || gen != 10 {
		t.Fatalf("live generation %d, %v; want 10", gen, err)
	}
	if ips := s.Resolve(); len(ips) == 0 {
		t.Fatal("endpoint has no addresses")
	}
}

func TestCleanupNeverDeletesTheLivePlan(t *testing.T) {
	s := NewStore(plan(1))
	s.Add(plan(10))
	(&Enactor{Store: s, Safe: true}).CleanUp(plan(10), keep)

	if ips := s.Resolve(); len(ips) == 0 {
		t.Fatal("cleanup deleted the live plan")
	}
}
