package ep07

import "testing"

func runDay(guarded, unknown bool) *Issuer {
	b := NewIssuer(guarded)
	for _, m := range Day(unknown) {
		b.Handle(m)
	}
	return b
}

func TestBugPaysOutADeclinedPayment(t *testing.T) {
	b := runDay(false, false)
	if got := b.Bal["card:bob"]; got != 510 {
		t.Fatalf("want Bob at $510 (the declined $500 paid from the bank's own money), got $%d", got)
	}
	if got := b.Bal["issuer"]; got != 500 {
		t.Fatalf("want the bank's own money down to $500, got $%d", got)
	}
}

func TestBooksBalanceWithTheBugIn(t *testing.T) {
	if !runDay(false, true).BooksBalance(Start) {
		t.Fatal("double entry should still balance: the money moved from the bank to Bob, both sides recorded")
	}
}

func TestGuardGivesBackOnlyWhatWasHeld(t *testing.T) {
	b := runDay(true, true)
	if got := b.Bal["card:bob"]; got != 10 {
		t.Fatalf("want Bob still at $10, got $%d", got)
	}
	if len(b.Review) != 2 {
		t.Fatalf("want the reversal with no hold and the unknown message both sent to review, got %d", len(b.Review))
	}
}

func TestGuardReleasesARealHold(t *testing.T) {
	b := NewIssuer(true)
	b.Handle(Msg{"A2", Auth, "alice", 42})
	if got := b.Handle(Msg{"A2", Reversal, "alice", 42}); got != "released $42 hold" {
		t.Fatalf("got %q", got)
	}
	if b.Bal["card:alice"] != 100 || b.Bal["hold:alice"] != 0 {
		t.Fatalf("want Alice back to $100 with nothing held, got %v", b.Bal)
	}
}

func TestReconcileFindsTheFakeRefund(t *testing.T) {
	missing := Reconcile(runDay(false, false).Paid, NetworkFile())
	if len(missing) != 1 || missing[0].Ref != "X1" {
		t.Fatalf("want only X1 (the reversal the network never paid for), got %v", missing)
	}
}
