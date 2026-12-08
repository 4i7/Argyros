---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-08T02:44:25.341Z"
x-argyros-observed-at: "2026-12-08T01:44:25.341Z"
x-argyros-expired-after: "2026-12-08T04:44:25.341Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "fde5abd8ddfeb8fbac5fdc5732ad4ea820252ea4f9331cc0f98affbb1e08f055"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "27e601ebe43242c967cef22481724b8f247506c86a4f04398e1f84b171e58b9c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "afad8e110158040000568b13b65142f9397bcbd49685030a2f06564afee8ed87"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "85baa9641b170de9c6d79b25425aff6e0710b0cd5a6ee34c4c1ba99adc75e0f2"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-08T02:22:09.303029201Z | 2026-12-08T03:22:09.303029201Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-08T01:44:25.341Z. Fetched UTC: 2026-12-08T02:22:10.714907255Z. Reference-only from 2026-12-08T02:44:25.341Z; no immediate purchase advice from 2026-12-08T04:44:25.341Z. Evaluate against the reader's current clock.

Rows: 87; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899999 | 63 | unknown | unknown | 2026-12-08T01:44:25.341Z | listed |
| 610511015 | Wrathful Ego | 5269998 | 19 | unknown | unknown | 2026-12-08T01:44:25.341Z | listed |
| 610511013 | Wrathful Mind | 4349999 | 14 | unknown | unknown | 2026-12-08T01:44:25.341Z | listed |
| 610511014 | Wrathful Will | 3250000 | 54 | unknown | unknown | 2026-12-08T01:44:25.341Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 350000 | 2 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 180000 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 3889 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 56000 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 29998 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 8800 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 48999 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 500 | 4 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 4000 | 4 |

Showing up to 12 of 10 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
