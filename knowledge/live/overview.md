---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-27T08:44:25.417Z"
x-argyros-observed-at: "2026-12-27T07:44:25.417Z"
x-argyros-expired-after: "2026-12-27T10:44:25.417Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "7ecd438d0c246a49f159e6bb3b5c9df85649787fd6409641c34456b81dcbf32f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "c3b17f734d27308e65fbe68b97283ac48c8880cec14c827e09945152b36f25dd"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "76263bb0e31d2542d9c56911247a3462a6846d187a7fd8917f927889eb90da66"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "152d0a320487e331537b506f16a8020e5402ce76037f4a334016eeefeb1752f2"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-27T07:52:20.585177149Z | 2026-12-27T08:52:20.585177149Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-27T07:44:25.417Z. Fetched UTC: 2026-12-27T07:52:21.934306593Z. Reference-only from 2026-12-27T08:44:25.417Z; no immediate purchase advice from 2026-12-27T10:44:25.417Z. Evaluate against the reader's current clock.

Rows: 93; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 999998 | 38 | -0.0001000001000001 | 3598 | 2026-12-27T07:44:25.417Z | listed |
| 610511015 | Wrathful Ego | 2700000 | 50 | -3.5679845708775315 | 3598 | 2026-12-27T07:44:25.417Z | listed |
| 610511013 | Wrathful Mind | 1800000 | 32 | -10 | 3598 | 2026-12-27T07:44:25.417Z | listed |
| 610511014 | Wrathful Will | 2499998 | 33 | -3.846230769230769 | 3598 | 2026-12-27T07:44:25.417Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610680054 | Pujery | ask\_drop\_watch | 3000 | 5 |
| 610660025 | Sapphire Gemstone | ask\_drop\_watch | 4000 | 36 |
| 602460001 | Sealed Black Fragment Wings | ask\_rise\_watch | 594000 | 20 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 590000 | 21 |
| 610660030 | Fine Ruby Gemstone | ask\_drop\_watch | 8008 | 6 |
| 610660026 | Diamond Gemstone | ask\_rise\_watch | 4499 | 25 |
| 610650012 | Asvata Log | ask\_rise\_watch | 6000 | 6 |
| 610511013 | Wrathful Mind | ask\_drop\_watch | 1800000 | 32 |
| 516530001 | Amplify Stone (Unique) | ask\_drop\_watch | 188888 | 40 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 150000 | 3 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 900000 | 1 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 75000000 | 4 |

Showing up to 12 of 27 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
