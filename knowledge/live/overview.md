---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-31T02:44:25.499Z"
x-argyros-observed-at: "2026-12-31T01:44:25.499Z"
x-argyros-expired-after: "2026-12-31T04:44:25.499Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "1f5d8bf13c460c37e1ea21dba0f9b7cac2bcac63b9987a6ddafadb40369e31ea"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2f8b5c16fe255f2de1e844194e4fc7151eb9797dadcfa962a44f8cff240cb90a"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "203f6389294bc5c2d350970b0cdf909fc0a0662d7c3700e779c92facc7f17174"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "07a2a30dd5a2527b7c56909df1aa0cf1a06f9caa99a17dc086fdad7858544e87"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-31T01:55:21.681725761Z | 2026-12-31T02:55:21.681725761Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-31T01:44:25.499Z. Fetched UTC: 2026-12-31T01:55:22.771153351Z. Reference-only from 2026-12-31T02:44:25.499Z; no immediate purchase advice from 2026-12-31T04:44:25.499Z. Evaluate against the reader's current clock.

Rows: 93; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899000 | 36 | 0 | 3600 | 2026-12-31T01:44:25.499Z | listed |
| 610511015 | Wrathful Ego | 3280000 | 11 | 0 | 3600 | 2026-12-31T01:44:25.499Z | listed |
| 610511013 | Wrathful Mind | 2300000 | 21 | 0 | 3600 | 2026-12-31T01:44:25.499Z | listed |
| 610511014 | Wrathful Will | 3188888 | 6 | 9.961655172413794 | 3600 | 2026-12-31T01:44:25.499Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 68000 | 39 |
| 610660033 | Pure Ruby Gemstone | ask\_rise\_watch | 150000 | 8 |
| 610511014 | Wrathful Will | ask\_rise\_watch | 3188888 | 6 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 640000 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 60000000 | 4 |
| 610530001 | Refining Stone | thin\_listing\_risk | 1199 | 2 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 749 | 4 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 4200 | 2 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 8400 | 2 |
| 610680043 | Coriolus | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 7000 | 4 |
| 610680050 | Ohkra | thin\_listing\_risk | 4666 | 1 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
