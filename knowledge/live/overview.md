---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-22T15:44:23.663Z"
x-argyros-observed-at: "2026-12-22T14:44:23.663Z"
x-argyros-expired-after: "2026-12-22T17:44:23.663Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e242f81510b5cc6f1fa527a59cb7021e87b1c1bb9e698e03b933ba264635701b"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "13e7b02218ec2aa19ef95955a35f35472e74a48c333958210d6e151734ec2d0c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "dfa642e3213179fb202f66fe448b013b3881673d1f64080f472c6249f9d5b942"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "64e6056bb746b8a8d29923c108c9ebd6e515d74a1da38b8f567be3743559a04a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-22T15:02:35.906584963Z | 2026-12-22T16:02:35.906584963Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-22T14:44:23.663Z. Fetched UTC: 2026-12-22T15:02:37.502275596Z. Reference-only from 2026-12-22T15:44:23.663Z; no immediate purchase advice from 2026-12-22T17:44:23.663Z. Evaluate against the reader's current clock.

Rows: 93; listed: 77; listed at this observation: 77; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 849997 | 84 | unknown | unknown | 2026-12-22T14:44:23.663Z | listed |
| 610511015 | Wrathful Ego | 3000000 | 63 | unknown | unknown | 2026-12-22T14:44:23.663Z | listed |
| 610511013 | Wrathful Mind | 2888888 | 24 | unknown | unknown | 2026-12-22T14:44:23.663Z | listed |
| 610511014 | Wrathful Will | 2850000 | 21 | unknown | unknown | 2026-12-22T14:44:23.663Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 71500000 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 15999 | 2 |
| 610670043 | Azpha | thin\_listing\_risk | 6650 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 2 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 16000 | 1 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 2 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 100000 | 1 |

Showing up to 12 of 23 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
