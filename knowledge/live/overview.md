---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T19:44:25.477Z"
x-argyros-observed-at: "2026-12-19T18:44:25.477Z"
x-argyros-expired-after: "2026-12-19T21:44:25.477Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "f1f7f5746221f8ce63595e24821eb9a2f083093b79e48aa8f172198a0085de39"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "247a5ab7d6dc204186d4b9bc77d32223f26d3a542bde7adb1fa7431372e0b063"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "36e7002e2f01b80e70fe177a48810d15924b56daf2ff9571e73b94c28bf83d0e"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "dc961f48fa6fb3e98f1904ec915f3de85b0cdda8e016629ee2e3fecadf0531fe"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T19:02:29.359160837Z | 2026-12-19T20:02:29.359160837Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T18:44:25.477Z. Fetched UTC: 2026-12-19T19:02:31.024348923Z. Reference-only from 2026-12-19T19:44:25.477Z; no immediate purchase advice from 2026-12-19T21:44:25.477Z. Evaluate against the reader's current clock.

Rows: 92; listed: 62; listed at this observation: 62; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1111111 | 8 | 13.378673469387754 | 3599 | 2026-12-19T18:44:25.477Z | listed |
| 610511015 | Wrathful Ego | 3680000 | 73 | -0.5405136595982863 | 3599 | 2026-12-19T18:44:25.477Z | listed |
| 610511013 | Wrathful Mind | 2900000 | 44 | 3.5714285714285716 | 3599 | 2026-12-19T18:44:25.477Z | listed |
| 610511014 | Wrathful Will | 3150000 | 11 | 1.6129032258064515 | 3599 | 2026-12-19T18:44:25.477Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650014 | Fine Asvata Log | ask\_rise\_watch | 15999 | 20 |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 70000 | 21 |
| 602460006 | Sealed Dark Veil Wings | ask\_drop\_watch | 550000 | 17 |
| 610620016 | Radiant Orichalcum Ore | ask\_rise\_watch | 1300000 | 5 |
| 610650012 | Asvata Log | ask\_drop\_watch | 8000 | 5 |
| 610512002 | Soft Balaur Meat | ask\_rise\_watch | 16485 | 13 |
| 610610016 | Radiant Odyle | ask\_rise\_watch | 1111111 | 8 |
| 610660036 | Radiant Ruby Gemstone | ask\_rise\_watch | 1100000 | 6 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1290000 | 2 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1139000 | 3 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5486 | 4 |
| 610610015 | Pure Odyle | thin\_listing\_risk | 184000 | 4 |

Showing up to 12 of 31 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
