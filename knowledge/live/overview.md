---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T05:44:24.55Z"
x-argyros-observed-at: "2026-12-19T04:44:24.55Z"
x-argyros-expired-after: "2026-12-19T07:44:24.55Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "91beba6abdc8f24705b7336a2b9a6f1ca704250abb0cce3d26ff4682bd7753d7"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "4f3951ab238b6ec74462208e8af97ddf2e20c73c7a2da08eabbfa41046d6acbf"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "b22378ceda0819ccddf1ddfb03d465c03821cf85f3b49ec0c4bf48378f14ed40"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "6d134e0ba7f7782a7760f7d0581156032afb3267148a346e5e2f9a177cdecbf6"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T05:02:18.771070308Z | 2026-12-19T06:02:18.771070308Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T04:44:24.55Z. Fetched UTC: 2026-12-19T05:02:20.653142321Z. Reference-only from 2026-12-19T05:44:24.55Z; no immediate purchase advice from 2026-12-19T07:44:24.55Z. Evaluate against the reader's current clock.

Rows: 92; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 939982 | 43 | -0.0015957497736694905 | 3599 | 2026-12-19T04:44:24.55Z | listed |
| 610511015 | Wrathful Ego | 3879900 | 56 | 0.7766233766233767 | 3599 | 2026-12-19T04:44:24.55Z | listed |
| 610511013 | Wrathful Mind | 3119899 | 47 | 0.00006410468037887148 | 3599 | 2026-12-19T04:44:24.55Z | listed |
| 610511014 | Wrathful Will | 3490000 | 27 | 2.6470588235294117 | 3599 | 2026-12-19T04:44:24.55Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610610015 | Pure Odyle | ask\_rise\_watch | 170000 | 33 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 170000 | 21 |
| 610660034 | Radiant Sapphire Gemstone | ask\_rise\_watch | 1250000 | 12 |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 47000 | 12 |
| 610530001 | Refining Stone | ask\_rise\_watch | 635 | 13 |
| 610660025 | Sapphire Gemstone | ask\_drop\_watch | 4000 | 19 |
| 610660030 | Fine Ruby Gemstone | ask\_drop\_watch | 9000 | 8 |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 490000 | 26 |
| 602460003 | Sealed Ancient Aullaeu Wings | ask\_drop\_watch | 500000 | 15 |
| 610610014 | Fine Odyle | ask\_drop\_watch | 9000 | 72 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 300000 | 1 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 120000 | 3 |

Showing up to 12 of 33 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
