package ep06

import (
	"errors"
	"sync"
	"testing"
)

func pair() (*Platform, *Platform) {
	old, neu := NewPlatform(), NewPlatform()
	for _, p := range []*Platform{old, neu} {
		p.Open("sam", "sam-current", 120000)
		p.Open("rita", "rita-current", 450000)
		p.Link("sam", "rita-current")
	}
	return old, neu
}

func TestShadowReadReturnsOldAndLogsDifference(t *testing.T) {
	old, neu := pair()
	ShowLinkedAsOwned(neu)
	s := &Shadow{Old: old, New: neu}
	if got := s.Accounts("sam"); len(got) != 1 || got[0] != "sam-current" {
		t.Fatalf("customer should get the old platform's answer, got %v", got)
	}
	s.Accounts("rita")
	want := "sam: old [sam-current], new [rita-current sam-current]"
	if d := s.Diffs(); len(d) != 1 || d[0] != want {
		t.Fatalf("want one diff %q, got %v", want, d)
	}
}

func TestDualWriteCrashLeavesPlatformsDisagreeing(t *testing.T) {
	old, neu := pair()
	err := DualWrite(old, neu, Change{ID: "c1", Account: "sam-current", Pence: -2500}, true)
	if !errors.Is(err, ErrCrash) {
		t.Fatalf("want ErrCrash, got %v", err)
	}
	if o, n := old.Balance("sam-current"), neu.Balance("sam-current"); o != 117500 || n != 120000 {
		t.Fatalf("want old 117500 and new 120000, got %d and %d", o, n)
	}
}

func TestOutboxConvergesAfterLostReply(t *testing.T) {
	old, neu := pair()
	old.Write(Change{ID: "c1", Account: "sam-current", Pence: -2500})
	old.Write(Change{ID: "c2", Account: "sam-current", Pence: -1000})
	var order []string
	calls := 0
	send := func(c Change) error {
		calls++
		if calls == 1 {
			return errors.New("network down")
		}
		if neu.Apply(c) {
			order = append(order, c.ID)
		}
		if calls == 2 {
			return errors.New("reply lost") // delivered, then sent again next round
		}
		return nil
	}
	for i := 0; old.Pending() > 0; i++ {
		if i > 10 {
			t.Fatal("relay never drained the outbox")
		}
		Relay(old, send)
	}
	if o, n := old.Balance("sam-current"), neu.Balance("sam-current"); o != n || n != 116500 {
		t.Fatalf("want both 116500, got old %d new %d", o, n)
	}
	if len(order) != 2 || order[0] != "c1" || order[1] != "c2" {
		t.Fatalf("changes applied out of order or twice: %v", order)
	}
}

func TestWriteWhileRelaying(t *testing.T) {
	old, neu := pair()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			old.Write(Change{ID: string(rune('a'+i%26)) + string(rune('0'+i/26)), Account: "sam-current", Pence: -100})
		}(i)
		go func() { defer wg.Done(); Relay(old, func(c Change) error { neu.Apply(c); return nil }) }()
	}
	wg.Wait()
	for old.Pending() > 0 {
		Relay(old, func(c Change) error { neu.Apply(c); return nil })
	}
	if o, n := old.Balance("sam-current"), neu.Balance("sam-current"); o != n || o != 115000 {
		t.Fatalf("want both 115000, got old %d new %d", o, n)
	}
}

func TestMoney(t *testing.T) {
	for pence, want := range map[int]string{117500: "£1,175.00", 5: "£0.05", -2500: "-£25.00", 123456789: "£1,234,567.89"} {
		if got := Money(pence); got != want {
			t.Errorf("Money(%d) = %q, want %q", pence, got, want)
		}
	}
}
