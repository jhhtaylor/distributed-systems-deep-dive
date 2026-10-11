# EP04: The Race That Took Down Half the Internet (AWS us-east-1, 2025)

On 20 October 2025 the DNS record for DynamoDB's regional endpoint in us-east-1 was left with no addresses. DynamoDB itself and its data were fine; nothing could find it. EC2, Lambda, load balancers and a long list of other AWS services depended on it, and the knock-on effects lasted around fifteen hours.

## What the code shows

A Planner writes numbered DNS plans. Enactors apply them, each one independently: check the plan is newer than the live one, write it, then clean up plans far older than the one just applied.

* **Unsafe (the outage):** Enactor A checks plan 2 against live plan 1, then stalls. Enactor B applies plan 10 in the gap. A wakes up and writes plan 2 over plan 10, because its check was made before it stalled. B's cleanup then deletes plan 2 for being old, and plan 2 is the live one, so the endpoint resolves to nothing. Enactor C can't repair it either, because the plan it would diff against is gone.
* **Safe:** the write is a compare-and-swap (only go through if the live plan is still the one A checked), so A's stale write is refused, and cleanup never deletes the live plan.
* **The race detector doesn't catch it.** Every read and write in `Store` holds the lock, so `go test -race` and `go run -race` are both clean. It's a race in the order of operations, not a data race.

```sh
go run ./ep04-aws-dns-race/cmd/demo
```

```
Check, then write, then clean up. Enactor A is slow between its check and its write.

Unsafe: blind write, cleanup deletes anything old
  enactor B wrote plan 10
  enactor A wrote plan 2: true
  enactor B cleaned up plans older than 7
  dynamodb.us-east-1.amazonaws.com -> (no addresses)
  enactor C can't apply plan 11: generation 2: live plan no longer exists

Safe: compare-and-swap write, cleanup never deletes the live plan
  enactor B wrote plan 10
  enactor A wrote plan 2: false
  enactor B cleaned up plans older than 7
  dynamodb.us-east-1.amazonaws.com -> [10.0.10.1 10.0.10.2]
```

The demo uses real goroutines and sleeps. The tests put B's work between A's check and A's write through a `BeforeWrite` hook instead, so the race happens on every run rather than when the timing happens to line up.

## Reconstruction

AWS hasn't published the code. This follows the sequence in AWS's post-event summary (delayed Enactor, newer plans, cleanup of plans much older than the one just applied, a staleness check made at the start of the apply). The data structures, the cleanup window and the "can't apply" behaviour are simplified stand-ins.

## Sources

* AWS, "Summary of the Amazon DynamoDB Service Disruption in the Northern Virginia (US-EAST-1) Region," aws.amazon.com/message/101925/.
