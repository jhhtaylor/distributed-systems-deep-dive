# Bonus: the Microsoft 365 outage (12 to 13 November 2026)

On the afternoon of Thursday 12 November 2026, Exchange Online, the system behind Outlook, stopped answering for users in dozens of countries, and with it the parts of Teams, Copilot and Microsoft's security tools that use it. It took about 18 hours to come back. Microsoft said traffic hadn't gone up: "a large number of servers being unexpectedly unavailable" left the rest overloaded, servers were failing their automated health checks, and "a process on the affected servers responsible for establishing secure connections becomes overwhelmed". On Friday it said the issue was "introduced by an issue during an earlier network capacity upgrade that surfaced following a recent network change", and that it "restored services gradually, validating stability at each stage".

This is a toy model, not Microsoft's code. Microsoft's post-incident report wasn't out when it was written, and every number is invented. It models the reading that fits Microsoft's updates: a **metastable failure** (Bronson, Aghayev, Charapko and Zhu, HotOS 2021), where a system running close to its limit is knocked over and its own recovery keeps it down after the trigger has gone.

## What the code shows

Twenty servers at 85% of capacity. From minute 2 to minute 5, four of them vanish. A server pushed past its capacity fails its health check and is held out for a three-minute restart. When a server comes back, all its clients reconnect, and every new secure connection, retries included, costs extra work.

* **No limits:** every server fails its health check, they all come back together, the reconnections knock them all out again, and it never recovers.
* **Health checks may hold out at most 4 more servers** (past that, keep the rest serving even if they look unwell; AWS calls the extreme version failing open): it keeps serving, but unlimited retries pile up and service slides.
* **Retries capped at 5% of requests:** on its own, no better than no limits.
* **Both:** about two thirds served during the trigger, servers come back a few at a time, and it's at 100% three minutes after the trigger ends, with the backlog draining.

```sh
go run ./bonus-microsoft-365-outage/cmd/demo
```

```
No limits
min  available  in service  served  waiting
  0         20          20    100%        0
  1         20          20    100%        0
  2         16           0      0%     1700
  3          0           0      0%     3400
  4          0           0      0%     5100
  5         20           0      0%     6800
  6          0           0      0%     8500
  7          0           0      0%    10200
  8         20           0      0%    11900
  9          0           0      0%    13600
 10          0           0      0%    15300
 11         20           0      0%    17000
 12          0           0      0%    18700
 13          0           0      0%    20400
 14         20           0      0%    22100
 15          0           0      0%    23800

Health checks hold out at most 4
min  available  in service  served  waiting
  0         20          20    100%        0
  1         20          20    100%        0
  2         16          12     71%      500
  3         12          12     51%     1077
  4         12          12     39%     1702
  5         20          16     39%     2079
  6         16          16     36%     2406
  7         16          16     33%     2745
  8         20          16     30%     3121
  9         16          16     28%     3481
 10         16          16     26%     3850
 11         20          16     24%     4245
 12         16          16     22%     4627
 13         16          16     21%     5015
 14         20          16     19%     5424
 15         16          16     18%     5822

Retries capped at 5% of requests
min  available  in service  served  waiting
  0         20          20    100%        0
  1         20          20    100%        0
  2         16           0      0%     1700
  3          0           0      0%     3400
  4          0           0      0%     5100
  5         20           0      0%     6800
  6          0           0      0%     8500
  7          0           0      0%    10200
  8         20           0      0%    11900
  9          0           0      0%    13600
 10          0           0      0%    15300
 11         20           0      0%    17000
 12          0           0      0%    18700
 13          0           0      0%    20400
 14         20           0      0%    22100
 15          0           0      0%    23800

Both limits
min  available  in service  served  waiting
  0         20          20    100%        0
  1         20          20    100%        0
  2         16          12     71%      500
  3         12          12     66%     1017
  4         12          12     66%     1534
  5         20          16     79%     1816
  6         16          16     88%     1939
  7         16          16     88%     2061
  8         20          20    100%     1976
  9         20          20    100%     1891
 10         20          20    100%     1806
 11         20          20    100%     1721
 12         20          20    100%     1636
 13         20          20    100%     1551
 14         20          20    100%     1466
 15         20          20    100%     1381
```

## Sources

* Microsoft 365 status feed, incidents EX1550543 and MO1550821, 12 to 13 November 2026.
* Lexiang Huang et al., [Metastable Failures in the Wild](https://www.usenix.org/conference/osdi22/presentation/huang-lexiang), OSDI 2022.
* Nathan Bronson, Abutalib Aghayev, Aleksey Charapko and Timothy Zhu, Metastable Failures in Distributed Systems, HotOS 2021.
* David Yanacek, [Implementing health checks](https://aws.amazon.com/builders-library/implementing-health-checks/), Amazon Builders' Library, 2019.
