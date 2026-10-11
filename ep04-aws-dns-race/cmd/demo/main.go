package main

import (
	"fmt"
	"sync"
	"time"

	dnsrace "github.com/jhhtaylor/distributed-systems-deep-dive/ep04-aws-dns-race"
)

const endpoint = "dynamodb.us-east-1.amazonaws.com"

func plan(gen int) dnsrace.Plan {
	return dnsrace.Plan{Gen: gen, IPs: []string{fmt.Sprintf("10.0.%d.1", gen), fmt.Sprintf("10.0.%d.2", gen)}}
}

func show(s *dnsrace.Store) {
	if ips := s.Resolve(); len(ips) > 0 {
		fmt.Printf("  %s -> %v\n", endpoint, ips)
	} else {
		fmt.Printf("  %s -> (no addresses)\n", endpoint)
	}
}

// run uses real goroutines and real sleeps: A is the slow Enactor, B the fast
// one. The tests pin the same interleaving down with a hook instead.
func run(safe bool) {
	s := dnsrace.NewStore(plan(1))
	slow := func() { time.Sleep(50 * time.Millisecond) }
	a := &dnsrace.Enactor{Name: "A", Store: s, Safe: safe, BeforeWrite: slow}
	b := &dnsrace.Enactor{Name: "B", Store: s, Safe: safe}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		s.Add(plan(2))
		ok, _ := a.Apply(plan(2))
		fmt.Printf("  enactor A wrote plan 2: %v\n", ok)
	}()
	go func() {
		defer wg.Done()
		time.Sleep(10 * time.Millisecond)
		for g := 3; g <= 10; g++ {
			s.Add(plan(g))
		}
		b.Apply(plan(10))
		fmt.Println("  enactor B wrote plan 10")
		time.Sleep(60 * time.Millisecond) // the rest of B's endpoints
		b.CleanUp(plan(10), 3)
		fmt.Println("  enactor B cleaned up plans older than 7")
	}()
	wg.Wait()

	show(s)
	s.Add(plan(11))
	c := &dnsrace.Enactor{Name: "C", Store: s, Safe: safe}
	if _, err := c.Apply(plan(11)); err != nil {
		fmt.Printf("  enactor C can't apply plan 11: %v\n", err)
	}
}

func main() {
	fmt.Println("Check, then write, then clean up. Enactor A is slow between its check and its write.")
	fmt.Println("\nUnsafe: blind write, cleanup deletes anything old")
	run(false)
	fmt.Println("\nSafe: compare-and-swap write, cleanup never deletes the live plan")
	run(true)
}
