package ep05

import "testing"

func run(c Check) int {
	b := &Bank{}
	r := NewRunner(c, b)
	r.Schedule(Instruction{ID: "acme-payroll/jenny", Payee: "Jenny", Pence: 176450, Due: "2021-12-24"})
	r.Run("2021-12-24", true)
	r.Run("2021-12-25", false)
	r.Schedule(Instruction{ID: "acme-payroll/jenny", Payee: "Jenny", Pence: 176450, Due: "2022-01-24"})
	r.Run("2022-01-24", false)
	return b.Sent
}

func TestNoCheckPaysTwice(t *testing.T) {
	if got := run(NoCheck); got != 3 {
		t.Fatalf("want 3 sends (Christmas twice + January), got %d", got)
	}
}

func TestContentCheckBlocksNextMonth(t *testing.T) {
	if got := run(ByContent); got != 1 {
		t.Fatalf("want 1 send (January wrongly blocked), got %d", got)
	}
}

func TestInstructionCheckPaysOncePerDate(t *testing.T) {
	if got := run(ByInstruction); got != 2 {
		t.Fatalf("want 2 sends (Christmas once + January), got %d", got)
	}
}

// Two runs racing on the same day must still produce one payment.
func TestInstructionCheckUnderConcurrentRuns(t *testing.T) {
	for i := 0; i < 200; i++ {
		b := &Bank{}
		r := NewRunner(ByInstruction, b)
		r.Schedule(Instruction{ID: "acme-payroll/jenny", Payee: "Jenny", Pence: 176450, Due: "2021-12-24"})
		done := make(chan bool)
		go func() { r.Run("2021-12-24", true); done <- true }()
		go func() { r.Run("2021-12-24", true); done <- true }()
		<-done
		<-done
		if b.Sent != 1 {
			t.Fatalf("run %d: want 1 send, got %d", i, b.Sent)
		}
	}
}
