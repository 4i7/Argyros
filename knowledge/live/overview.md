---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-07T12:44:25.67Z"
x-argyros-observed-at: "2026-12-07T11:44:25.67Z"
x-argyros-expired-after: "2026-12-07T14:44:25.67Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c5758f6013a7daf367c2bb45d9ad24e8fbeb990f7d33fe8cc08976a80cddc9cb"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "3653ffe89f66bd68118bb2230a235ef2622ce44d5a2ce7c30d53b07d1390f501"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "a72c2fea57dab71480a2469317b4fc1a2b5157117798a452037398dfca04d43c"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "1f73e334db295615d8ad131d2aa80b2cea305b863c30e33bc592253f360e158b"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-07T12:14:17.505035582Z | 2026-12-07T13:14:17.505035582Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-07T11:44:25.67Z. Fetched UTC: 2026-12-07T12:14:19.158836147Z. Reference-only from 2026-12-07T12:44:25.67Z; no immediate purchase advice from 2026-12-07T14:44:25.67Z. Evaluate against the reader's current clock.

Rows: 87; listed: 72; listed at this observation: 72; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 889897 | 85 | unknown | unknown | 2026-12-07T11:44:25.67Z | listed |
| 610511015 | Wrathful Ego | 5000000 | 5 | unknown | unknown | 2026-12-07T11:44:25.67Z | listed |
| 610511013 | Wrathful Mind | 4398000 | 30 | unknown | unknown | 2026-12-07T11:44:25.67Z | listed |
| 610511014 | Wrathful Will | 3150000 | 88 | unknown | unknown | 2026-12-07T11:44:25.67Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 349999 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 355555 | 3 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 98000 | 3 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 56000 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 29998 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 3899 | 1 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 48998 | 2 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 500 | 4 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 4300 | 4 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 3200 | 1 |
| 610740015 | Magic Crystal | thin\_listing\_risk | 449 | 1 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
