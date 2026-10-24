package main

import (
	"fmt"

	"github.com/jhhtaylor/distributed-systems-deep-dive/ep05-santander-duplicate-payments"
)

func main() {
	jenny := func(due string) ep05.Instruction {
		return ep05.Instruction{ID: "acme-payroll/jenny", Payee: "Jenny", Pence: 176450, Due: due}
	}
	for _, c := range []struct {
		name  string
		check ep05.Check
	}{
		{"No check: trust the schedule", ep05.NoCheck},
		{"Check by content: same payee and amount means duplicate", ep05.ByContent},
		{"Check by instruction: same instruction and due date means duplicate", ep05.ByInstruction},
	} {
		bank := &ep05.Bank{}
		r := ep05.NewRunner(c.check, bank)
		r.Schedule(jenny("2021-12-24"))
		r.Run("2021-12-24", true)  // pays, but the batch is never marked done
		r.Run("2021-12-25", false) // so the next day's run picks it up again
		r.Schedule(jenny("2022-01-24"))
		r.Run("2022-01-24", false) // next month's wage
		fmt.Println(c.name)
		for _, l := range bank.Log {
			fmt.Println("  " + l)
		}
		fmt.Printf("  payments sent: %d (should be 2)\n\n", bank.Sent)
	}
}
