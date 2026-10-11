// Package dnsrace reconstructs the race behind the AWS us-east-1 outage of
// 20 October 2025. A Planner writes numbered DNS plans for DynamoDB's
// regional endpoint; several Enactors apply them independently. Each Enactor
// checks that its plan is newer than the live one, then writes it, then
// cleans up plans far older than the one it applied.
//
// The check and the write are two separate steps. If one Enactor is slow
// between them, another can apply a much newer plan in the gap; the slow one
// then overwrites it with its old plan, and the fast one's cleanup deletes
// that old plan, which is now the live one. The endpoint is left with no
// addresses.
//
// The fix modelled here is two rules: the write is a compare-and-swap (it
// only goes through if the live plan is still the one checked), and cleanup
// never deletes the live plan.
package dnsrace

import (
	"errors"
	"fmt"
	"sync"
)

var ErrInconsistent = errors.New("live plan no longer exists")

type Plan struct {
	Gen int
	IPs []string
}

// Store is the DNS side: the plans written so far and which one is live.
// Every method takes the lock, so there is no data race anywhere in here;
// the bug is in the order the Enactors call it.
type Store struct {
	mu    sync.Mutex
	plans map[int]Plan
	live  int
}

func NewStore(first Plan) *Store {
	return &Store{plans: map[int]Plan{first.Gen: first}, live: first.Gen}
}

func (s *Store) Add(p Plan) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.plans[p.Gen] = p
}

// LiveGen returns the live generation, or ErrInconsistent if that plan has
// been deleted out from under it.
func (s *Store) LiveGen() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.plans[s.live]; !ok {
		return 0, fmt.Errorf("generation %d: %w", s.live, ErrInconsistent)
	}
	return s.live, nil
}

// Resolve is what a client looking up the endpoint gets back.
func (s *Store) Resolve() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.plans[s.live].IPs
}

func (s *Store) setLive(gen int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.live = gen
}

func (s *Store) compareAndSwapLive(expected, next int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.live != expected {
		return false
	}
	s.live = next
	return true
}

func (s *Store) deleteOlderThan(gen int, protectLive bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for g := range s.plans {
		if g < gen && !(protectLive && g == s.live) {
			delete(s.plans, g)
		}
	}
}

type Enactor struct {
	Name  string
	Store *Store
	Safe  bool

	// BeforeWrite runs between the check and the write. Tests use it to put
	// another Enactor's work in exactly that gap on every run, instead of
	// sleeping and hoping the timing lines up.
	BeforeWrite func()
}

// Apply returns whether the plan was written.
func (e *Enactor) Apply(p Plan) (bool, error) {
	seen, err := e.Store.LiveGen()
	if err != nil {
		return false, err
	}
	if p.Gen <= seen {
		return false, nil
	}
	if e.BeforeWrite != nil {
		e.BeforeWrite()
	}
	if e.Safe {
		return e.Store.compareAndSwapLive(seen, p.Gen), nil
	}
	e.Store.setLive(p.Gen)
	return true, nil
}

// CleanUp deletes plans more than keep generations behind the one just applied.
func (e *Enactor) CleanUp(applied Plan, keep int) {
	e.Store.deleteOlderThan(applied.Gen-keep, e.Safe)
}
