---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-06T15:44:41.989Z"
x-argyros-observed-at: "2026-12-06T14:44:41.989Z"
x-argyros-expired-after: "2026-12-06T17:44:41.989Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "d227105c50454a9ccfdc0755e122572ea91953d0ab72c2129b1e008a2702e1af"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a493b0c3961ff6a706d03d4134fd34383c8daf2f9426cc7f34868304965b6dfc"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "58ad6dc1bc3c547df566525f735af8e9ab7e7879fe1526232cc4d8725bd1ebb1"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "85cc2645e7bf91fe066b9a2dc4b1f3024ba4a238a06845622799a25e84c93aa4"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-06T15:26:45.685741008Z | 2026-12-06T16:26:45.685741008Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-06T14:44:41.989Z. Fetched UTC: 2026-12-06T15:26:47.041123532Z. Reference-only from 2026-12-06T15:44:41.989Z; no immediate purchase advice from 2026-12-06T17:44:41.989Z. Evaluate against the reader's current clock.

Rows: 87; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 999996 | 26 | unknown | unknown | 2026-12-06T14:44:41.989Z | listed |
| 610511015 | Wrathful Ego | 4955554 | 14 | unknown | unknown | 2026-12-06T14:44:41.989Z | listed |
| 610511013 | Wrathful Mind | 4430000 | 51 | unknown | unknown | 2026-12-06T14:44:41.989Z | listed |
| 610511014 | Wrathful Will | 3333333 | 52 | unknown | unknown | 2026-12-06T14:44:41.989Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 1000000 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 355555 | 3 |
| 610660025 | Sapphire Gemstone | thin\_listing\_risk | 5300 | 3 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 165000 | 3 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 220000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 1090000 | 2 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 13900 | 3 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680050 | Ohkra | thin\_listing\_risk | 5800 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 5900 | 4 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 6000 | 2 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
