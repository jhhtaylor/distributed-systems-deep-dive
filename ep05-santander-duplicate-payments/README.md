# EP05: Christmas Day, Paid Twice (Santander UK, 2021)

On Christmas Day 2021 Santander UK sent about 75,000 payments a second time, for around 2,000 business customers: wages, supplier payments and standing orders, about £130 million in all. The bank called it a "scheduling issue" and paid the duplicates from its own reserves, then had to get the money back from people at other banks.

## What the code shows

A scheduler pays every instruction still marked pending on the day it runs. On the 24th the payments go out but the batch is never marked done, so the run on the 25th picks the same instructions up again. Jenny's wage is £1,764.50, and the same instruction pays her again on 24 January.

* **No check (the incident):** the scheduler trusts its list, so Christmas is paid twice. Three payments where there should be two.
* **Check by content:** "same payee and same amount means it's a duplicate". It stops the Christmas duplicate, then blocks January's wage too, because next month's wage looks exactly like this month's. One payment where there should be two.
* **Check by instruction:** the key is the instruction and the date it's due for. Christmas is paid once and January goes through. Two payments.

In each case the key is claimed before any money moves, and the claim is the only thing that decides whether a payment goes out.

```sh
go run ./ep05-santander-duplicate-payments/cmd/demo
```

```
No check: trust the schedule
  2021-12-24  sent    £1,764.50 to Jenny, for 2021-12-24
  2021-12-25  sent    £1,764.50 to Jenny, for 2021-12-24
  2022-01-24  sent    £1,764.50 to Jenny, for 2022-01-24
  payments sent: 3 (should be 2)

Check by content: same payee and amount means duplicate
  2021-12-24  sent    £1,764.50 to Jenny, for 2021-12-24
  2021-12-25  skipped Jenny, for 2021-12-24: already paid
  2022-01-24  skipped Jenny, for 2022-01-24: already paid
  payments sent: 1 (should be 2)

Check by instruction: same instruction and due date means duplicate
  2021-12-24  sent    £1,764.50 to Jenny, for 2021-12-24
  2021-12-25  skipped Jenny, for 2021-12-24: already paid
  2022-01-24  sent    £1,764.50 to Jenny, for 2022-01-24
  payments sent: 2 (should be 2)
```

The tests pin down all three outcomes, plus two runs racing on the same day: the claim is checked and recorded under one lock, so only one of them sends.

## Reconstruction

Santander never published an incident report or its code. This is how this kind of bug happens, not a description of Santander's scheduler. The incident's scale and the "scheduling issue" wording are from the bank's own statements; the missed "mark done", the run on the 25th and the choice of key are a plausible mechanism, simplified to what's needed to see it.

`claim()` is an in-memory map behind a mutex. In a real payment system it's one row insert into a claims table with a unique constraint on the key (`INSERT ... ON CONFLICT DO NOTHING` in Postgres), so two schedulers can't both win, as shown in the video's Act 8.

## Sources

* Santander UK plc, Annual Report 2021 on Form 20-F, pp.9, 32, 134 ("a system scheduling issue", "largely recovered with non-material amounts outstanding").
* Santander UK press statement, 30 December 2021, as reported by the BBC: "Santander: Bank hands out £130m in Christmas blunder."
* Business Insider, "A bank accidentally paid thousands of people more than $175 million on Christmas Day due to a technical glitch," 31 December 2021 (Jenny's £1,764.50).
* Stripe API reference, "Idempotent requests."
* PostgreSQL documentation, `INSERT ... ON CONFLICT`.
