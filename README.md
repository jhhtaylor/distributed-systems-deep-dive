# Distributed Systems Deep Dive

Code for my YouTube videos about how real systems work underneath the headlines: outages, banking stories, and new developments in databases and infrastructure. One folder per episode, each with a small runnable model of the mechanism and tests that pin down the behaviour shown in the video.

Channel: [youtube.com/@jhhtaylor](https://www.youtube.com/@jhhtaylor)

| Episode | Story | Folder | What the code shows |
|---|---|---|---|
| 01 | The night RBS forgot everyone's balance (2012) | [ep01-rbs-batch-vs-queue](ep01-rbs-batch-vs-queue) | A sequential batch run halting on one bad job, vs an event-driven queue with a dead-letter queue; plus PACELC's latency vs consistency trade-off |
| 02 | Why a central bank relocated $10bn of gold (DNB, 2026) | [ep02-dnb-gold-migration](ep02-dnb-gold-migration) | A live migration with two independent paths (lift-and-shift, re-derive at destination) and a total that never changes when one path fails |
| 03 | Phantom nodes: Monzo's Cassandra outage (2019) | [ep03-monzo-quorum](ep03-monzo-quorum) | A token ring where nodes join without their data, and why quorum reads then return "row not found" |
| 04 | The race that took down half the internet (AWS us-east-1, 2025) | [ep04-aws-dns-race](ep04-aws-dns-race) | Two DNS Enactors racing a check-then-act, leaving DynamoDB's endpoint with no addresses; fixed with compare-and-swap and a cleanup that never deletes the live plan |
| 05 | Christmas Day, paid twice (Santander UK, 2021) | [ep05-santander-duplicate-payments](ep05-santander-duplicate-payments) | A scheduler that re-runs an unfinished batch and pays wages twice; a "same payee, same amount" check that then blocks next month's wage; and an idempotency key (instruction + due date) claimed before the money moves |
| 06 | TSB's move off the Lloyds platform (2018) | [ep06-tsb-migration](ep06-tsb-migration) | Shadow reads that catch a wrong answer before a customer sees it, why you can't shadow writes (the dual write problem), and an outbox that gets every change to the new platform exactly once |
| 07 | How Revolut lost $20 million to declined card payments (2022) | [ep07-revolut-refund-loophole](ep07-revolut-refund-loophole) | A reversal handled as a payout, so a declined payment becomes free money while the books still balance; a guard that only gives back what was held and fails closed; and a reconciler that catches it against the card network's record |
| Bonus | Why Microsoft couldn't just turn it back on (Microsoft 365, Nov 2026) | [bonus-microsoft-365-outage](bonus-microsoft-365-outage) | Health checks pulling overloaded servers, restarts swamped by reconnections, and the two limits (a cap on how many servers checks can hold out, a retry budget) that let it recover |

## Running it

Needs Go 1.21 or later.

```sh
go test ./...                              # every episode's tests
go run ./ep03-monzo-quorum/cmd/demo        # one episode's demo
```

## A note on accuracy

Where a company's real code isn't public, the model is a reconstruction of the mechanism described in their postmortems and public reporting, simplified to what's needed to see it work (or fail). Each episode's README says which it is and links to the sources.
