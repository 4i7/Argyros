---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-11T14:44:24.664Z"
x-argyros-observed-at: "2026-12-11T13:44:24.664Z"
x-argyros-expired-after: "2026-12-11T16:44:24.664Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "9c41cb346d7b195441080d4c103e9e74c0931f50161a32b3f663ffdd0e140bd8"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "e18e216f8eb2ae66b8259cc4cd8ab207222a4a8d630ebb620408e898b2928ba6"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c2980d4517b2df3c94274d6704912901c028919ee9f1772a45f977abdb9741e3"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "6cf3b45b69e7c4460e071f7c9b37d7c5512670cf06972b84ad29d2f21e1b7e34"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-11T14:02:24.942201919Z | 2026-12-11T15:02:24.942201919Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-11T13:44:24.664Z. Fetched UTC: 2026-12-11T14:02:25.955790456Z. Reference-only from 2026-12-11T14:44:24.664Z; no immediate purchase advice from 2026-12-11T16:44:24.664Z. Evaluate against the reader's current clock.

Rows: 87; listed: 64; listed at this observation: 64; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 880000 | 25 | unknown | unknown | 2026-12-11T13:44:24.664Z | listed |
| 610511015 | Wrathful Ego | 4579999 | 78 | unknown | unknown | 2026-12-11T13:44:24.664Z | listed |
| 610511013 | Wrathful Mind | 4200000 | 61 | unknown | unknown | 2026-12-11T13:44:24.664Z | listed |
| 610511014 | Wrathful Will | 3600000 | 59 | unknown | unknown | 2026-12-11T13:44:24.664Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 1400 | 2 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 2552 | 2 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 169999 | 4 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 3500 | 2 |
| 610680050 | Ohkra | thin\_listing\_risk | 5500 | 3 |
| 610720011 | Strong Leather | thin\_listing\_risk | 25000 | 2 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 14500 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 55000 | 1 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
