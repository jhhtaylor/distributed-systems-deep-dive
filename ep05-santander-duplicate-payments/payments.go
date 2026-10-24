// Package ep05 is a reconstruction, not Santander's code. Santander never
// published how its scheduler worked; this shows how this class of bug happens.
package ep05

import (
	"fmt"
	"sync"
)

// Instruction is what the client asked for: pay this person this much on this date.
type Instruction struct {
	ID    string // the client's standing instruction, e.g. "acme-payroll/jenny"
	Payee string
	Pence int
	Due   string // the payment date it's for, e.g. "2021-12-24"
}

// Check decides whether a payment has already been made.
type Check int

const (
	NoCheck       Check = iota // trust the schedule
	ByContent                  // same payee and amount = duplicate
	ByInstruction              // same instruction and due date = duplicate
)

// Bank is where money actually leaves. Once Send returns, there is no undo.
type Bank struct {
	mu   sync.Mutex
	Sent int
	Log  []string
}

func (b *Bank) Send(in Instruction, runDay string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Sent++
	b.Log = append(b.Log, fmt.Sprintf("%s  sent    £%s to %s, for %s", runDay, money(in.Pence), in.Payee, in.Due))
}

func (b *Bank) note(line string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Log = append(b.Log, line)
}

func money(p int) string {
	return fmt.Sprintf("%d,%03d.%02d", p/100000, p/100%1000, p%100)
}

// Runner is the scheduler: each day it pays every instruction still marked pending.
type Runner struct {
	Check   Check
	Bank    *Bank
	mu      sync.Mutex
	pending []Instruction
	seen    map[string]bool // what this runner has recorded as paid
}

func NewRunner(c Check, b *Bank) *Runner { return &Runner{Check: c, Bank: b, seen: map[string]bool{}} }

func (r *Runner) Schedule(in Instruction) { r.pending = append(r.pending, in) }

func (r *Runner) key(in Instruction) string {
	switch r.Check {
	case ByContent:
		return fmt.Sprintf("%s|%d", in.Payee, in.Pence)
	case ByInstruction:
		return in.ID + "|" + in.Due
	}
	return ""
}

// claim records the payment as taken before any money moves. It returns false
// if this key was already claimed. In a real system this is one row insert
// against a unique constraint, so two runs can't both win.
func (r *Runner) claim(in Instruction) bool {
	if r.Check == NoCheck {
		return true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	k := r.key(in)
	if r.seen[k] {
		return false
	}
	r.seen[k] = true
	return true
}

// Run pays everything pending on runDay. If markDoneFails is true, the payments
// go out but the batch is never marked as finished: the "scheduling issue".
func (r *Runner) Run(runDay string, markDoneFails bool) {
	for _, in := range r.pending {
		if in.Due > runDay {
			continue
		}
		if !r.claim(in) {
			r.Bank.note(fmt.Sprintf("%s  skipped %s, for %s: already paid", runDay, in.Payee, in.Due))
			continue
		}
		r.Bank.Send(in, runDay)
	}
	if !markDoneFails {
		r.pending = nil
	}
}
