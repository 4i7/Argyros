---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T16:44:23.857Z"
x-argyros-observed-at: "2026-12-16T15:44:23.857Z"
x-argyros-expired-after: "2026-12-16T18:44:23.857Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "0f0d51fbd2d681ef3a46cc9efac80aed4c5e5311c382fcc781bfac055ab353f9"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "0e94e62819622e9223ed240cef445c1516b98466dfeff735e60af4c153535a48"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "b742a38e64a21f977865166fcb310e192c9a16979a952e6aa003957945bbaf3d"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "a1a619504e6063e729f1380797e43b0ce74b13d756a6a7b9ed5c9755adbb40fd"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T16:02:36.202360091Z | 2026-12-16T17:02:36.202360091Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T15:44:23.857Z. Fetched UTC: 2026-12-16T16:02:37.506661602Z. Reference-only from 2026-12-16T16:44:23.857Z; no immediate purchase advice from 2026-12-16T18:44:23.857Z. Evaluate against the reader's current clock.

Rows: 91; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 93; accepted: 91; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 924000 | 17 | -0.6451612903225806 | 3599 | 2026-12-16T15:44:23.857Z | listed |
| 610511015 | Wrathful Ego | 4399999 | 35 | -2.2222227160494925 | 3599 | 2026-12-16T15:44:23.857Z | listed |
| 610511013 | Wrathful Mind | 3666664 | 17 | 0 | 3599 | 2026-12-16T15:44:23.857Z | listed |
| 610511014 | Wrathful Will | 3158999 | 4 | 9.349999030768933 | 3599 | 2026-12-16T15:44:23.857Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 222222 | 11 |
| 610710012 | Fine Robust Balaur Horn | ask\_drop\_watch | 222222 | 9 |
| 610650016 | Pure Asvata Log | ask\_rise\_watch | 149798 | 8 |
| 610670047 | Fresh Azpha | ask\_rise\_watch | 14900 | 9 |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_drop\_watch | 410000 | 46 |
| 610710007 | Fine Hard Balaur Horn | ask\_rise\_watch | 61997 | 6 |
| 610650012 | Asvata Log | thin\_listing\_risk | 10000 | 4 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999999 | 4 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 239999 | 4 |
| 610511014 | Wrathful Will | thin\_listing\_risk | 3158999 | 4 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 950000 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |

Showing up to 12 of 24 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
