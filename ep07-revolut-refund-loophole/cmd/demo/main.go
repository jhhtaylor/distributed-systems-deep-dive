package main

import (
	"flag"
	"fmt"

	"github.com/jhhtaylor/distributed-systems-deep-dive/ep07-revolut-refund-loophole"
)

func main() {
	mode := flag.String("mode", "bug", "bug | guard | reconcile")
	flag.Parse()
	b := ep07.NewIssuer(*mode == "guard")
	for _, m := range ep07.Day(*mode == "guard") {
		fmt.Printf("%-9s %-3s %-6s $%-4d %s\n", m.Kind, m.Ref, m.Card, m.Amount, b.Handle(m))
	}
	fmt.Printf("books balance: %s\n", map[bool]string{true: "OK", false: "NO"}[b.BooksBalance(ep07.Start)])
	fmt.Printf("bob: $%d\n", b.Bal["card:bob"])
	if *mode == "reconcile" {
		fmt.Println("reconcile against the network file:")
		missing := map[string]bool{}
		for _, m := range ep07.Reconcile(b.Paid, ep07.NetworkFile()) {
			missing[m.Ref] = true
		}
		for _, p := range b.Paid {
			status := "matched"
			if missing[p.Ref] {
				status = fmt.Sprintf("NO MATCH: $%d paid, no %s in network file", p.Amount, p.Ref)
			}
			fmt.Printf("  %-9s %-3s $%-4d %s\n", p.Kind, p.Ref, p.Amount, status)
		}
	}
}
