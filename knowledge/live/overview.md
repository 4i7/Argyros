---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-24T16:44:24.816Z"
x-argyros-observed-at: "2026-12-24T15:44:24.816Z"
x-argyros-expired-after: "2026-12-24T18:44:24.816Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "3e8b9998d89c96277af74e52296efeead8a211a659d431e1435c5d4a0594e72c"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a8f126bb672a82f2ab7226f91477387a6e0cf4e0a7f995c45197b1e133f37425"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "953b36a5e6538cfbef2998113b6aff86a30edadc6a206ec6614c0ff9eca52f86"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "832c5ccf358dc7c9a9e6dfeb454e6d8d29c3f23f258f183b39cb9117ccc065d5"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-24T16:39:14.796705115Z | 2026-12-24T17:39:14.796705115Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-24T15:44:24.816Z. Fetched UTC: 2026-12-24T16:39:16.173231073Z. Reference-only from 2026-12-24T16:44:24.816Z; no immediate purchase advice from 2026-12-24T18:44:24.816Z. Evaluate against the reader's current clock.

Rows: 93; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1200000 | 2 | 26.315922437813093 | 3599 | 2026-12-24T15:44:24.816Z | listed |
| 610511015 | Wrathful Ego | 2699990 | 45 | -0.00037037037037037035 | 3599 | 2026-12-24T15:44:24.816Z | listed |
| 610511013 | Wrathful Mind | 2249999 | 48 | -1.3158333333333334 | 3599 | 2026-12-24T15:44:24.816Z | listed |
| 610511014 | Wrathful Will | 2499998 | 46 | -7.407481481481481 | 3599 | 2026-12-24T15:44:24.816Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 516520001 | Amplify Stone (Heroic) | ask\_rise\_watch | 621111 | 14 |
| 610660025 | Sapphire Gemstone | ask\_drop\_watch | 5200 | 13 |
| 610660030 | Fine Ruby Gemstone | ask\_drop\_watch | 10996 | 8 |
| 610660031 | Pure Sapphire Gemstone | ask\_drop\_watch | 200000 | 21 |
| 610610015 | Pure Odyle | ask\_drop\_watch | 138585 | 41 |
| 610512002 | Soft Balaur Meat | ask\_drop\_watch | 20000 | 6 |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 200000 | 9 |
| 600590001 | Balaur's Essence | ask\_rise\_watch | 50000 | 24 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1299999 | 1 |
| 610610016 | Radiant Odyle | thin\_listing\_risk | 1200000 | 2 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 3576 | 2 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 644995 | 3 |

Showing up to 12 of 32 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
