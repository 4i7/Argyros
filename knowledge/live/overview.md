---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-06T17:44:24.048Z"
x-argyros-observed-at: "2026-12-06T16:44:24.048Z"
x-argyros-expired-after: "2026-12-06T19:44:24.048Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "8b15d07067c5ac980df711c22ab098a52d21c15da90762bff4c0821072f7f327"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "b379358088fc3b5329cdc102165c3ff0e1ebfa0b0a9d8ba49c2a2de0bc24aab3"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c55008b3372d0536b44043553263042360ddc34f38f03b63c42bf795588c520f"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "93f3e0d942afbd164d19a7cc8c79659d0ee865d73993b03f1fcceea7896f1608"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-06T17:18:55.063856669Z | 2026-12-06T18:18:55.063856669Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-06T16:44:24.048Z. Fetched UTC: 2026-12-06T17:18:55.999805344Z. Reference-only from 2026-12-06T17:44:24.048Z; no immediate purchase advice from 2026-12-06T19:44:24.048Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 929998 | 51 | unknown | unknown | 2026-12-06T16:44:24.048Z | listed |
| 610511015 | Wrathful Ego | 4980000 | 11 | unknown | unknown | 2026-12-06T16:44:24.048Z | listed |
| 610511013 | Wrathful Mind | 4480000 | 49 | unknown | unknown | 2026-12-06T16:44:24.048Z | listed |
| 610511014 | Wrathful Will | 3499995 | 49 | unknown | unknown | 2026-12-06T16:44:24.048Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 270000 | 4 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 1100000 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 355555 | 3 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 1050000 | 4 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680049 | Morfa | thin\_listing\_risk | 9000 | 3 |
| 610680054 | Pujery | thin\_listing\_risk | 5980 | 3 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 6000 | 3 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 98000 | 4 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 29998 | 1 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 30000 | 4 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
