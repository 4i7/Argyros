---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-17T14:44:25.304Z"
x-argyros-observed-at: "2026-12-17T13:44:25.304Z"
x-argyros-expired-after: "2026-12-17T16:44:25.304Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "cd673cfbecf8be7430ffc5c48963cd47d4836a45441cddfc4a4c32b032e0b6bf"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "886512279dd7c944a3d583c27e0a9360e55c683ac045692873605dc66079445f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "880f115765b1423f952f1eb8e8b957926449b4673cc39b3ae88b13c15b8fd9ff"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "96095b5dcf59c591b0257b4bc75edd67bfde02828971e2d82bbadb4765f18c43"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-17T14:02:57.767585032Z | 2026-12-17T15:02:57.767585032Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-17T13:44:25.304Z. Fetched UTC: 2026-12-17T14:02:59.190194411Z. Reference-only from 2026-12-17T14:44:25.304Z; no immediate purchase advice from 2026-12-17T16:44:25.304Z. Evaluate against the reader's current clock.

Rows: 92; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 30 | unknown | unknown | 2026-12-17T13:44:25.304Z | listed |
| 610511015 | Wrathful Ego | 4150000 | 28 | unknown | unknown | 2026-12-17T13:44:25.304Z | listed |
| 610511013 | Wrathful Mind | 3300000 | 50 | unknown | unknown | 2026-12-17T13:44:25.304Z | listed |
| 610511014 | Wrathful Will | 3599999 | 32 | unknown | unknown | 2026-12-17T13:44:25.304Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 599999 | 3 |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 666666 | 4 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 78000000 | 1 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 2000 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 149999 | 3 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 6600 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 200000 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 200000 | 3 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 61997 | 2 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 53997 | 3 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
