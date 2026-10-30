package main

import (
	"errors"
	"fmt"

	"github.com/jhhtaylor/distributed-systems-deep-dive/ep06-tsb-migration"
)

// pair builds the old platform and a copy of it: Sam, and his mum Rita, whose account Sam can
// act on because he holds power of attorney for her.
func pair() (*ep06.Platform, *ep06.Platform) {
	old, neu := ep06.NewPlatform(), ep06.NewPlatform()
	for _, p := range []*ep06.Platform{old, neu} {
		p.Open("sam", "sam-current", 120000)
		p.Open("rita", "rita-current", 450000)
		p.Link("sam", "rita-current")
	}
	return old, neu
}

func main() {
	fmt.Println("1. Shadow reads: the customer gets the old answer, the new one is compared")
	old, neu := pair()
	ep06.ShowLinkedAsOwned(neu)
	s := &ep06.Shadow{Old: old, New: neu}
	for _, who := range []string{"rita", "sam"} {
		fmt.Printf("  %s sees %v\n", who, s.Accounts(who))
	}
	for _, d := range s.Diffs() {
		fmt.Println("  DIFF " + d)
	}

	fmt.Println("\n2. Dual write: change both platforms, crash in between")
	old, neu = pair()
	err := ep06.DualWrite(old, neu, ep06.Change{ID: "pay-0001", Account: "sam-current", Pence: -2500}, true)
	fmt.Printf("  error: %v\n", err)
	fmt.Printf("  old says Sam has %s, new says %s\n", ep06.Money(old.Balance("sam-current")), ep06.Money(neu.Balance("sam-current")))

	fmt.Println("\n3. Outbox: one local write, then a relay that retries")
	old, neu = pair()
	old.Write(ep06.Change{ID: "pay-0002", Account: "sam-current", Pence: -2500})
	attempt := 0
	send := func(c ep06.Change) error {
		attempt++
		switch attempt {
		case 1:
			return errors.New("network down")
		case 2:
			neu.Apply(c)
			return errors.New("reply lost") // it arrived, but the relay can't know that
		}
		if !neu.Apply(c) {
			fmt.Printf("  new platform: %s already applied, ignored\n", c.ID)
		}
		return nil
	}
	for round := 1; old.Pending() > 0; round++ { // running the relay again is the retry
		d, err := ep06.Relay(old, send)
		if err != nil {
			fmt.Printf("  relay round %d: delivered %d, %v\n", round, d, err)
		} else {
			fmt.Printf("  relay round %d: delivered %d\n", round, d)
		}
	}
	fmt.Printf("  old says Sam has %s, new says %s\n", ep06.Money(old.Balance("sam-current")), ep06.Money(neu.Balance("sam-current")))
}
