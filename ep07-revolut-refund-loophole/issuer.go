// Package ep07 is a reconstruction, not Revolut's code. Nobody has published the
// real mechanism; this is a tiny card issuer that shows how this class of bug
// happens, the guard that stops it, and the check that catches it anyway.
package ep07

import "fmt"

// Kind is the type of card-network message.
type Kind string

const (
	Auth     Kind = "auth"     // can this card pay? if yes, hold the money
	Reversal Kind = "reversal" // undo an authorisation: let go of the hold
	Clearing Kind = "clearing" // the shop takes the held money
	Refund   Kind = "refund"   // the shop sends money back
)

// Msg is one message from the card network.
type Msg struct {
	Ref    string
	Kind   Kind
	Card   string
	Amount int
}

// Issuer is the bank behind the card.
type Issuer struct {
	Guarded bool
	Bal     map[string]int // accounts: card:<name>, hold:<name>, network, issuer (the bank's own money)
	Holds   map[string]int // ref -> amount held
	Paid    []Msg          // every credit to a customer: what the reconciler checks
	Review  []Msg          // messages a person has to look at
}

// Start is the total in every account at the start of the day.
const Start = 1110

// NewIssuer opens the day: Alice has $100, Bob $10, the bank $1,000 of its own.
func NewIssuer(guarded bool) *Issuer {
	return &Issuer{Guarded: guarded, Bal: map[string]int{"card:alice": 100, "card:bob": 10, "issuer": 1000}, Holds: map[string]int{}}
}

// Day is the video's day of messages: Alice buys and gets a refund, Bob tries $500
// he doesn't have and the network reverses it. unknown adds a message type the code
// has never seen.
func Day(unknown bool) []Msg {
	day := []Msg{
		{"A1", Auth, "alice", 42},
		{"A1", Clearing, "alice", 42},
		{"R1", Refund, "alice", 8},
		{"X1", Auth, "bob", 500},
		{"X1", Reversal, "bob", 500},
	}
	if unknown {
		day = append(day, Msg{"X2", Kind("cancel-us"), "bob", 500})
	}
	return day
}

func (b *Issuer) move(from, to string, amt int) { b.Bal[from] -= amt; b.Bal[to] += amt }

// Handle applies one message and says what happened.
func (b *Issuer) Handle(m Msg) string {
	card, hold := "card:"+m.Card, "hold:"+m.Card
	switch m.Kind {
	case Auth:
		if b.Bal[card] < m.Amount {
			return "declined"
		}
		b.move(card, hold, m.Amount)
		b.Holds[m.Ref] = m.Amount
		return fmt.Sprintf("approved, $%d held", m.Amount)
	case Clearing:
		b.move(hold, "network", b.Holds[m.Ref])
		delete(b.Holds, m.Ref)
		return "settled"
	case Refund:
		b.move("network", card, m.Amount)
		b.Paid = append(b.Paid, m)
		return fmt.Sprintf("credited $%d", m.Amount)
	case Reversal:
		if !b.Guarded {
			b.move("issuer", card, m.Amount) // the bug: pays out as if money had been taken
			b.Paid = append(b.Paid, m)
			return fmt.Sprintf("credited $%d", m.Amount)
		}
		held, ok := b.Holds[m.Ref]
		if !ok {
			b.Review = append(b.Review, m)
			return "no hold: credited $0, sent to review"
		}
		b.move(hold, card, held)
		delete(b.Holds, m.Ref)
		return fmt.Sprintf("released $%d hold", held)
	default:
		if !b.Guarded {
			b.move("issuer", card, m.Amount) // falls through to the nearest branch
			return fmt.Sprintf("credited $%d", m.Amount)
		}
		b.Review = append(b.Review, m) // fail closed
		return "unknown message: credited $0, sent to review"
	}
}

// BooksBalance is check 1: every move has two sides, so the accounts always sum
// to what they started with. It passes with the bug in.
func (b *Issuer) BooksBalance(start int) bool {
	sum := 0
	for _, v := range b.Bal {
		sum += v
	}
	return sum == start
}

// Reconcile is check 2: every credit the issuer paid must be in the network's own
// record, same ref, same amount. It returns the ones that aren't.
func Reconcile(paid []Msg, network map[string]int) []Msg {
	var missing []Msg
	for _, p := range paid {
		if amt, ok := network[p.Ref]; !ok || amt != p.Amount {
			missing = append(missing, p)
		}
	}
	return missing
}

// NetworkFile is the card network's daily record of what really moved that day.
func NetworkFile() map[string]int { return map[string]int{"A1": 42, "R1": 8} }
