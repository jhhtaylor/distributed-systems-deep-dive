package cascade

import "testing"

func last(p Policy) Minute {
	ms := Run(p, 16)
	return ms[len(ms)-1]
}

func TestNoLimitsNeverRecovers(t *testing.T) {
	for _, m := range Run(Policy{MaxOut: Servers, RetryShare: Unlimited}, 16)[TriggerFrom:] {
		if m.InService != 0 {
			t.Fatalf("minute %d: %d servers in service, want 0 for the rest of the run", m.T, m.InService)
		}
	}
}

func TestEitherLimitAloneIsNotEnough(t *testing.T) {
	if m := last(Policy{MaxOut: 4, RetryShare: Unlimited}); m.Served > 0.25 {
		t.Errorf("health-check limit alone: served %.0f%% at the end, want it still sliding", 100*m.Served)
	}
	if m := last(Policy{MaxOut: Servers, RetryShare: 0.05}); m.InService != 0 {
		t.Errorf("retry budget alone: %d in service at the end, want 0", m.InService)
	}
}

func TestBothLimitsRecover(t *testing.T) {
	ms := Run(Policy{MaxOut: 4, RetryShare: 0.05}, 16)
	for _, m := range ms[TriggerFrom:TriggerTo] {
		if m.Served < 0.6 {
			t.Errorf("minute %d: served %.0f%% during the trigger, want about two thirds", m.T, 100*m.Served)
		}
	}
	for _, m := range ms[8:] {
		if m.Served != 1 || m.InService != Servers {
			t.Errorf("minute %d: %d in service, %.0f%% served, want full service", m.T, m.InService, 100*m.Served)
		}
	}
	if ms[15].Waiting >= ms[8].Waiting {
		t.Errorf("backlog not draining: %.0f at minute 8, %.0f at minute 15", ms[8].Waiting, ms[15].Waiting)
	}
}

func TestHealthChecksNeverHoldOutMoreThanTheLimit(t *testing.T) {
	for _, m := range Run(Policy{MaxOut: 4, RetryShare: 0.05}, 16) {
		lost := 0
		if m.T >= TriggerFrom && m.T < TriggerTo {
			lost = TriggerLost
		}
		if out := Servers - lost - m.InService; out > 4 {
			t.Errorf("minute %d: health checks hold out %d servers, limit is 4", m.T, out)
		}
	}
}
