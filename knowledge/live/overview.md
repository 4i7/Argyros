---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T14:44:23.223Z"
x-argyros-observed-at: "2026-12-20T13:44:23.223Z"
x-argyros-expired-after: "2026-12-20T16:44:23.223Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c0934a4de8269975aa85aeaf08e50f095a51754eda6033c3b94ca37e38bf3bc8"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "dc97b7bd54ee4fae23f3476572b2a34cecbbbdc8714209bff38aad746c74a8c4"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "eb38624f28a9872ab65e2c278f12a19aafaf502e71fce57aca4988ce2a013630"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "bf6aa428e9ee946fc4f732844f6fff186bfeb701e50102313eb3d479dff09347"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T14:02:31.443628759Z | 2026-12-20T15:02:31.443628759Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T13:44:23.223Z. Fetched UTC: 2026-12-20T14:02:32.850515466Z. Reference-only from 2026-12-20T14:44:23.223Z; no immediate purchase advice from 2026-12-20T16:44:23.223Z. Evaluate against the reader's current clock.

Rows: 92; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 960000 | 71 | 1.0526315789473684 | 3599 | 2026-12-20T13:44:23.223Z | listed |
| 610511015 | Wrathful Ego | 3150500 | 59 | -1.887539857700341 | 3599 | 2026-12-20T13:44:23.223Z | listed |
| 610511013 | Wrathful Mind | 2800000 | 42 | -3.4482758620689653 | 3599 | 2026-12-20T13:44:23.223Z | listed |
| 610511014 | Wrathful Will | 2990000 | 46 | -6.562441601526001 | 3599 | 2026-12-20T13:44:23.223Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660026 | Diamond Gemstone | ask\_drop\_watch | 3333 | 13 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 560000 | 8 |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 549999 | 12 |
| 610710008 | Fine Durable Balaur Horn | ask\_drop\_watch | 129000 | 9 |
| 610660032 | Pure Diamond Gemstone | ask\_drop\_watch | 166666 | 8 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 1090000 | 8 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 350000 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 5200 | 3 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 150000 | 4 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1289999 | 3 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 600000 | 4 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 848000 | 1 |

Showing up to 12 of 28 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
