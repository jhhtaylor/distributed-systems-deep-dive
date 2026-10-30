# EP06: TSB's move off the Lloyds platform (April 2018)

Over the weekend of 20 to 22 April 2018, TSB moved 5.2 million customers off the Lloyds Banking Group platform and onto Proteo4UK, a new platform built by its owner Sabadell. The data moved and the books balanced. Then, from Sunday evening, internet and mobile banking were "unstable and almost unusable" for days, and some customers saw details of accounts they shouldn't have. The FCA and PRA fined TSB £48.65m in December 2022.

This is a reconstruction, not TSB's or Sabadell's code.

## What the code shows

Three ways to let real traffic meet a new platform before you've bet the bank on it.

* **Shadow reads:** every read goes to both platforms. The customer gets the old platform's answer straight away; the new platform's is compared in the background, and any difference is logged. Sam holds power of attorney for his mum, Rita. The new platform shows Rita's account to Sam as if it were his, and the diff log catches it before any customer sees it.
* **The dual write problem:** you can't shadow writes, because sending a payment to both platforms pays it twice. Writing each change to both platforms instead has no transaction across them, so a crash between the two writes leaves them disagreeing about Sam's balance, and neither knows.
* **The outbox:** the old platform writes the change and an outbox row in one local transaction. A relay copies outbox rows to the new platform in order, one relay at a time, and a row only leaves the outbox once it's delivered. In the demo the network fails once, then a reply gets lost, so the relay sends the change again and the new platform ignores the ID it has already applied. Then both platforms agree.

```sh
go run ./ep06-tsb-migration/cmd/demo
```

```
1. Shadow reads: the customer gets the old answer, the new one is compared
  rita sees [rita-current]
  sam sees [sam-current]
  DIFF sam: old [sam-current], new [rita-current sam-current]

2. Dual write: change both platforms, crash in between
  error: crashed between the two writes
  old says Sam has £1,175.00, new says £1,200.00

3. Outbox: one local write, then a relay that retries
  relay round 1: delivered 0, network down
  relay round 2: delivered 0, reply lost
  new platform: pay-0002 already applied, ignored
  relay round 3: delivered 1
  old says Sam has £1,175.00, new says £1,175.00
```

```sh
go test -race ./ep06-tsb-migration/...
```

Sources: FCA Final Notice to TSB Bank plc (20 December 2022), PRA Final Notice to TSB (same date), and Slaughter and May, An Independent Review of TSB's 2018 Migration (published 19 November 2019).
