---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-22T18:44:24.398Z"
x-argyros-observed-at: "2026-12-22T17:44:24.398Z"
x-argyros-expired-after: "2026-12-22T20:44:24.398Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "9de63e24441beddc49a6c085aea7a290fa88bed29b306cb17caea68667f14952"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "052432ed935fd22fe68a40d5633982f68d57c99ac91c747b4a13f7ff8558fa63"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1c5fdd3494e73249e0a619fcfbd13d6f70ed7dfcd51c21a29e4ef457818222fa"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "47df773591ecdf3189c918dbcefae8a29b0ad05d4a57d76d5d0cf79db52e19ea"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-22T18:15:24.156224776Z | 2026-12-22T19:15:24.156224776Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-22T17:44:24.398Z. Fetched UTC: 2026-12-22T18:15:25.181327804Z. Reference-only from 2026-12-22T18:44:24.398Z; no immediate purchase advice from 2026-12-22T20:44:24.398Z. Evaluate against the reader's current clock.

Rows: 93; listed: 78; listed at this observation: 78; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 818000 | 81 | unknown | unknown | 2026-12-22T17:44:24.398Z | listed |
| 610511015 | Wrathful Ego | 2999998 | 52 | unknown | unknown | 2026-12-22T17:44:24.398Z | listed |
| 610511013 | Wrathful Mind | 2799999 | 32 | unknown | unknown | 2026-12-22T17:44:24.398Z | listed |
| 610511014 | Wrathful Will | 3000000 | 46 | unknown | unknown | 2026-12-22T17:44:24.398Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 71500000 | 1 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2494 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610670043 | Azpha | thin\_listing\_risk | 6000 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 2 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 16000 | 1 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 7000 | 1 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 1 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
