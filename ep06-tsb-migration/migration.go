// Package ep06 is a reconstruction, not TSB's or Sabadell's code. None of Proteo4UK's source
// is public; this shows the techniques that let real traffic meet a new platform before the
// switch: shadow reads, why you can't simply write to both platforms, and the outbox fix.
package ep06

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"
)

// Platform is one bank platform: the old one customers are on, or the new one being built.
type Platform struct {
	mu       sync.Mutex
	relaying sync.Mutex          // one relay at a time, or two would send the same changes
	accounts map[string][]string // customer -> accounts they own
	links    map[string][]string // customer -> accounts they can act on for someone else (power of attorney, nominee)
	showAll  bool                // the new platform's mapping bug: linked accounts shown as if owned
	balances map[string]int      // account -> pence
	applied  map[string]bool     // change IDs already applied (the receiver's dedupe, as in EP05)
	outbox   []Change            // changes still to copy to the other platform, saved with the balances
}

func NewPlatform() *Platform {
	return &Platform{accounts: map[string][]string{}, links: map[string][]string{}, balances: map[string]int{}, applied: map[string]bool{}}
}

func (p *Platform) Open(customer, account string, pence int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.accounts[customer] = append(p.accounts[customer], account)
	p.balances[account] = pence
}

func (p *Platform) Link(customer, account string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.links[customer] = append(p.links[customer], account)
}

// ShowLinkedAsOwned switches on the mapping bug in a new platform: accounts a customer can act
// on for someone else are listed as if they owned them. TSB's ~440 linked customers saw this
// kind of thing (FCA Final Notice 4.7); the real cause was in Proteo4UK's permissions mapping.
func ShowLinkedAsOwned(p *Platform) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.showAll = true
}

// Accounts is what the customer sees when they log in.
func (p *Platform) Accounts(customer string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := append([]string{}, p.accounts[customer]...)
	if p.showAll {
		out = append(out, p.links[customer]...)
	}
	sort.Strings(out)
	return out
}

func (p *Platform) Balance(account string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.balances[account]
}

// Change is one write: move this much into or out of this account.
type Change struct {
	ID      string
	Account string
	Pence   int
}

// Apply records a change once and reports whether it was new. A second delivery of the same
// change ID is ignored.
func (p *Platform) Apply(c Change) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.apply(c)
}

func (p *Platform) apply(c Change) bool {
	if p.applied[c.ID] {
		return false
	}
	p.applied[c.ID] = true
	p.balances[c.Account] += c.Pence
	return true
}

// ---------------------------------------------------------------- 1. shadow reads

// Shadow sends every read to both platforms. The customer gets the old platform's answer
// straight away; the new platform is asked in the background and any difference is logged,
// so a slow or broken new platform never touches the customer's request.
type Shadow struct {
	Old, New *Platform
	mu       sync.Mutex
	wg       sync.WaitGroup
	diffs    []string
}

func (s *Shadow) Accounts(customer string) []string {
	old := s.Old.Accounts(customer)
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		if neu := s.New.Accounts(customer); !slices.Equal(old, neu) {
			s.mu.Lock()
			s.diffs = append(s.diffs, fmt.Sprintf("%s: old %v, new %v", customer, old, neu))
			s.mu.Unlock()
		}
	}()
	return old
}

// Diffs waits for the background comparisons so far and returns what they found.
func (s *Shadow) Diffs() []string {
	s.wg.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.diffs...)
}

// ---------------------------------------------------------------- 2. the dual write problem

var ErrCrash = errors.New("crashed between the two writes")

// DualWrite applies a change to the old platform and then the new one. There is no
// transaction across two platforms. With crashAfterOld the process dies after the first write;
// in real life nothing is left running to retry the second, so the platforms disagree.
func DualWrite(old, neu *Platform, c Change, crashAfterOld bool) error {
	old.Apply(c)
	if crashAfterOld {
		return ErrCrash
	}
	neu.Apply(c)
	return nil
}

// ---------------------------------------------------------------- 3. the outbox

// Write applies the change and adds it to the outbox under the same lock, the stand-in here for
// one database transaction: anyone looking sees both or neither.
func (p *Platform) Write(c Change) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.apply(c)
	p.outbox = append(p.outbox, c)
}

// Relay makes one pass over p's outbox, sending changes in order and stopping at the first
// failure so they can't arrive out of order. A change leaves the outbox only once send has
// succeeded, so running Relay again retries it. send can succeed on the far side and still
// report an error (the reply got lost); the change is then sent again, which is why the receiver
// ignores IDs it has already applied.
func Relay(p *Platform, send func(Change) error) (delivered int, err error) {
	p.relaying.Lock()
	defer p.relaying.Unlock()
	p.mu.Lock()
	pending := append([]Change{}, p.outbox...)
	p.mu.Unlock()
	for _, c := range pending {
		if err = send(c); err != nil {
			break
		}
		delivered++
	}
	p.mu.Lock()
	p.outbox = p.outbox[delivered:]
	p.mu.Unlock()
	return delivered, err
}

func (p *Platform) Pending() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.outbox)
}

// Money formats pence as pounds, e.g. 117500 -> "£1,175.00".
func Money(p int) string {
	sign := ""
	if p < 0 {
		sign, p = "-", -p
	}
	pounds, s := p/100, ""
	for pounds >= 1000 {
		s = fmt.Sprintf(",%03d%s", pounds%1000, s)
		pounds /= 1000
	}
	return fmt.Sprintf("%s£%d%s.%02d", sign, pounds, s, p%100)
}
