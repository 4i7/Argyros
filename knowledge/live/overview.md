---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-27T01:44:26.551Z"
x-argyros-observed-at: "2026-12-27T00:44:26.551Z"
x-argyros-expired-after: "2026-12-27T03:44:26.551Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "03d395d726d7bb63bd97576af27ea03eef05cb703fa6e58c332700043955dfe6"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a2b5bf1fb23eb878266213ba13ed02d01e7317e3cbc8ca7c8456c09b410ec02a"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c7437b8a5e946bb590f0af19b7a7363a52f42e046ea1c094231a055c5cc08058"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "ab08bfa5c3a72472b2407201870fdcdd23afd17fca0ecd75a5bf1a6d8e31d6d3"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-27T01:44:16.624541702Z | 2026-12-27T02:44:16.624541702Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-27T00:44:26.551Z. Fetched UTC: 2026-12-27T01:44:18.411820482Z. Reference-only from 2026-12-27T01:44:26.551Z; no immediate purchase advice from 2026-12-27T03:44:26.551Z. Evaluate against the reader's current clock.

Rows: 93; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 910000 | 39 | unknown | unknown | 2026-12-27T00:44:26.551Z | listed |
| 610511015 | Wrathful Ego | 2849999 | 47 | unknown | unknown | 2026-12-27T00:44:26.551Z | listed |
| 610511013 | Wrathful Mind | 2000000 | 39 | unknown | unknown | 2026-12-27T00:44:26.551Z | listed |
| 610511014 | Wrathful Will | 2600000 | 30 | unknown | unknown | 2026-12-27T00:44:26.551Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 75000000 | 4 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1295 | 2 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 1333 | 2 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 150000 | 4 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 980000 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 155555 | 2 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1300000 | 3 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 9800 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 2900 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 3980 | 3 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 17000 | 2 |

Showing up to 12 of 23 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
