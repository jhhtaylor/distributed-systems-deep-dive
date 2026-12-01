# EP07: How Revolut Lost $20 Million to Declined Card Payments (2022)

In early 2022, according to people who spoke to the Financial Times, some declined card payments in Revolut's US business were turned into refunds paid from Revolut's own money. Organised groups found out, made purchases they knew would be declined, and took the refunds out of cash machines. The FT's sources put the loss at about $20 million. Revolut's 2022 annual report says £17 million, and that the loss was Revolut's, not its customers'. It was found months after it started, when a US partner bank told Revolut it was holding less cash than expected.

## What the code shows

A tiny card issuer and one day of card-network messages. Alice buys something for $42 and gets an $8 refund. Bob has $10 and tries to pay $500, so the payment is declined and the network sends a reversal to undo it.

* **The bug (`-mode bug`):** a reversal is handled as if money needs giving back, so Bob is credited $500 from the bank's own money even though nothing was ever held. Bob ends the day with $510. The books still balance: every move has two sides, the bank's money down and Bob's up, so the double-entry check passes with the bug in.
* **The guard (`-mode guard`):** a reversal can only give back money that was actually held. If there's no hold, it credits nobody and goes to a person. A message type the code doesn't recognise (`cancel-us`) fails closed the same way instead of falling through to the nearest branch. Bob stays at $10.
* **The reconciler (`-mode reconcile`):** the bug again, then every credit the issuer paid is checked against the card network's own record of the day. Alice's refund is there. Bob's $500 isn't, because no shop ever sent one, so it shows up as a mismatch the morning after.

```sh
go run ./ep07-revolut-refund-loophole/cmd/demo -mode bug
go run ./ep07-revolut-refund-loophole/cmd/demo -mode guard
go run ./ep07-revolut-refund-loophole/cmd/demo -mode reconcile
```

```
auth      A1  alice  $42   approved, $42 held
clearing  A1  alice  $42   settled
refund    R1  alice  $8    credited $8
auth      X1  bob    $500  declined
reversal  X1  bob    $500  credited $500
books balance: OK
bob: $510
reconcile against the network file:
  refund    R1  $8    matched
  reversal  X1  $500  NO MATCH: $500 paid, no X1 in network file
```

The tests pin down all three: the bug pays Bob $500 and the books still balance, the guard sends both the reversal and the unknown message to review (and still releases a real hold), and the reconciler flags only the reversal.

## Reconstruction

Revolut has never said exactly what went wrong or what it fixed. The FT's sources said only that it "stemmed from differences between European and US payment systems". The issuer here, the reversal handled as a payout and the three fixes are my reconstruction of how this class of bug happens, simplified to what's needed to see it, not Revolut's code. The loss figures, the timeline and the partner bank noticing the shortfall are from the FT and Revolut's annual reports.

In a real issuer the network's record is a daily settlement file with millions of rows, rules clear most mismatches automatically (timing, currency), and a person looks at every one that's left.

## Sources

* Siddharth Venkataramakrishnan and Akila Quinio, "Revolut's US payment flaws allowed thieves to steal $20mn", Financial Times, 9 July 2023.
* Revolut Group Holdings Ltd, 2022 Annual Report and Consolidated Financial Statements (approved 19 December 2023); 2023 Annual Report (28 June 2024).
* FCA, PS25/12, "Changes to the safeguarding regime for payments and e-money firms", 7 August 2025, in force 7 May 2026.
