---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-21T01:44:25.731Z"
x-argyros-observed-at: "2026-12-21T00:44:25.731Z"
x-argyros-expired-after: "2026-12-21T03:44:25.731Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "6138b1a26347dab10c75c0026b95667bfab1cee4f8d2eb9700f40265c0c17dd0"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "62c32aa807ee13647153c4a6743a4b40a44ffb50eef7cb9ed9a37405488f1713"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "e2e101f2e8c74f594300f3b3a376dc0cbc7c7429380c488fdc22f550d22edc70"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "9ef8626f1dd81cd8099107d1365abafe1b37e6c9d0eb5c27c1e0f191e932612b"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-21T01:12:09.307710697Z | 2026-12-21T02:12:09.307710697Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-21T00:44:25.731Z. Fetched UTC: 2026-12-21T01:12:10.841606545Z. Reference-only from 2026-12-21T01:44:25.731Z; no immediate purchase advice from 2026-12-21T03:44:25.731Z. Evaluate against the reader's current clock.

Rows: 92; listed: 64; listed at this observation: 64; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 944999 | 64 | unknown | unknown | 2026-12-21T00:44:25.731Z | listed |
| 610511015 | Wrathful Ego | 3555555 | 35 | unknown | unknown | 2026-12-21T00:44:25.731Z | listed |
| 610511013 | Wrathful Mind | 2900000 | 29 | unknown | unknown | 2026-12-21T00:44:25.731Z | listed |
| 610511014 | Wrathful Will | 3200000 | 26 | unknown | unknown | 2026-12-21T00:44:25.731Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 190000 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 28000 | 2 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 15500 | 2 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 9000 | 4 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 22222 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 17000 | 1 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 110000 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 500 | 2 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 2500 | 1 |

Showing up to 12 of 11 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
