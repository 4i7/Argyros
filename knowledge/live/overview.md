---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-27T16:44:23.686Z"
x-argyros-observed-at: "2026-12-27T15:44:23.686Z"
x-argyros-expired-after: "2026-12-27T18:44:23.686Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2da46fb548ec9416847e9be739e35049a1ae43b15b3ef5829a64b39d7a149064"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "9ca4ff1ed503af2f5c643f64562404eba20698579bb61aa24a71896d5ceaaec7"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "a66b65a8f9ad4f4046a2f85527cb437f7615224ba678b90408a47343c41c334f"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "c90e85ad3dbbb6bf3d8894803494223cfa19f9d7292e6841d957a98c6442fe01"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-27T16:02:18.415272236Z | 2026-12-27T17:02:18.415272236Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-27T15:44:23.686Z. Fetched UTC: 2026-12-27T16:02:20.20173913Z. Reference-only from 2026-12-27T16:44:23.686Z; no immediate purchase advice from 2026-12-27T18:44:23.686Z. Evaluate against the reader's current clock.

Rows: 93; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1111109 | 2 | 11.111011111011111 | 3599 | 2026-12-27T15:44:23.686Z | listed |
| 610511015 | Wrathful Ego | 2499950 | 27 | -10.716071428571428 | 3599 | 2026-12-27T15:44:23.686Z | listed |
| 610511013 | Wrathful Mind | 1800000 | 30 | -10 | 3599 | 2026-12-27T15:44:23.686Z | listed |
| 610511014 | Wrathful Will | 2350000 | 26 | -5.58032342154408 | 3599 | 2026-12-27T15:44:23.686Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530008 | Artisan's Refining Stone | ask\_drop\_watch | 640000 | 28 |
| 610660030 | Fine Ruby Gemstone | ask\_drop\_watch | 7000 | 10 |
| 610660025 | Sapphire Gemstone | ask\_rise\_watch | 4900 | 43 |
| 610620016 | Radiant Orichalcum Ore | ask\_rise\_watch | 1198888 | 12 |
| 610511015 | Wrathful Ego | ask\_drop\_watch | 2499950 | 27 |
| 610511013 | Wrathful Mind | ask\_drop\_watch | 1800000 | 30 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 200000 | 3 |
| 610620015 | Pure Orichalcum Ore | thin\_listing\_risk | 325000 | 2 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1200000 | 4 |
| 610610016 | Radiant Odyle | thin\_listing\_risk | 1111109 | 2 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 110000 | 3 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 135555 | 1 |

Showing up to 12 of 28 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
