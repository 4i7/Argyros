---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-31T17:44:25.678Z"
x-argyros-observed-at: "2026-12-31T16:44:25.678Z"
x-argyros-expired-after: "2026-12-31T19:44:25.678Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e08bbd9ac82a565fceb73a6287a91e01e880712b43f0c4e5829876d1cdd9c247"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "001c348a9751dea8326b0369825658dfee3ab3e2d735d4079c3183f501cc2fe8"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1f6b17d3e13d0e3e7bea9311da835d41dc3fec45b022632e9bb2a9927cb2d1bc"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "578c875e2d80747b544963241acb4fd990955c35258be9954b915c4b86938010"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-31T16:50:09.012161467Z | 2026-12-31T17:50:09.012161467Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-31T16:44:25.678Z. Fetched UTC: 2026-12-31T16:50:10.299736197Z. Reference-only from 2026-12-31T17:44:25.678Z; no immediate purchase advice from 2026-12-31T19:44:25.678Z. Evaluate against the reader's current clock.

Rows: 93; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 990000 | 18 | -0.2043291160422045 | 3600 | 2026-12-31T16:44:25.678Z | listed |
| 610511015 | Wrathful Ego | 2666666 | 32 | -6.10327679692845 | 3600 | 2026-12-31T16:44:25.678Z | listed |
| 610511013 | Wrathful Mind | 2033333 | 37 | 0 | 3600 | 2026-12-31T16:44:25.678Z | listed |
| 610511014 | Wrathful Will | 2999985 | 33 | 13.207066571370998 | 3600 | 2026-12-31T16:44:25.678Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610610015 | Pure Odyle | ask\_rise\_watch | 200000 | 11 |
| 610511014 | Wrathful Will | ask\_rise\_watch | 2999985 | 33 |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 64998 | 47 |
| 610620015 | Pure Orichalcum Ore | thin\_listing\_risk | 240000 | 4 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 181111 | 4 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 4500 | 1 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 5999 | 3 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 118799 | 1 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 640000 | 2 |
| 610650012 | Asvata Log | thin\_listing\_risk | 3980 | 4 |
| 610660025 | Sapphire Gemstone | thin\_listing\_risk | 4700 | 3 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 1000000 | 4 |

Showing up to 12 of 24 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
