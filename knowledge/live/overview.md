---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-22T07:44:25.403Z"
x-argyros-observed-at: "2026-12-22T06:44:25.403Z"
x-argyros-expired-after: "2026-12-22T09:44:25.403Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "08803b31bb1f3e9b36ed1a761cb0681fc9822fba09935d88f1ea174f8419626c"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "5f97621458b804c1b3071a99257dc0d68816191e17ca54f5e007bcf5ffde7fe1"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "f157e178c76950b22cee938d32bb2ac2afa278c6a9dc20213740ae87a5aec8a1"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "b7d40552e099f17050e0117cd15a98fd93405c07c97e90364f04e4795cbb49de"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-22T07:02:27.378415749Z | 2026-12-22T08:02:27.378415749Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-22T06:44:25.403Z. Fetched UTC: 2026-12-22T07:02:28.525298588Z. Reference-only from 2026-12-22T07:44:25.403Z; no immediate purchase advice from 2026-12-22T09:44:25.403Z. Evaluate against the reader's current clock.

Rows: 93; listed: 73; listed at this observation: 73; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 850000 | 88 | unknown | unknown | 2026-12-22T06:44:25.403Z | listed |
| 610511015 | Wrathful Ego | 3300000 | 34 | unknown | unknown | 2026-12-22T06:44:25.403Z | listed |
| 610511013 | Wrathful Mind | 2550000 | 31 | unknown | unknown | 2026-12-22T06:44:25.403Z | listed |
| 610511014 | Wrathful Will | 3000000 | 17 | unknown | unknown | 2026-12-22T06:44:25.403Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 71500000 | 1 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2496 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 199980 | 3 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 16000 | 2 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 15500 | 3 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |
| 610680050 | Ohkra | thin\_listing\_risk | 5150 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 1 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
