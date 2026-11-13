package main

import (
	"fmt"

	cascade "github.com/jhhtaylor/distributed-systems-deep-dive/bonus-microsoft-365-outage"
)

func main() {
	for _, p := range []cascade.Policy{
		{Name: "No limits", MaxOut: cascade.Servers, RetryShare: cascade.Unlimited},
		{Name: "Health checks hold out at most 4", MaxOut: 4, RetryShare: cascade.Unlimited},
		{Name: "Retries capped at 5% of requests", MaxOut: cascade.Servers, RetryShare: 0.05},
		{Name: "Both limits", MaxOut: 4, RetryShare: 0.05},
	} {
		fmt.Printf("\n%s\n", p.Name)
		fmt.Println("min  available  in service  served  waiting")
		for _, m := range cascade.Run(p, 16) {
			fmt.Printf("%3d  %9d  %10d  %5.0f%%  %7.0f\n", m.T, m.Available, m.InService, 100*m.Served, m.Waiting)
		}
	}
}
