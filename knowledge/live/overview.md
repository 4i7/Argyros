---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-27T15:44:25.123Z"
x-argyros-observed-at: "2026-12-27T14:44:25.123Z"
x-argyros-expired-after: "2026-12-27T17:44:25.123Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "82da38321837689639223566f574bb1e2544b8442ab0938c32c55dc32d7877f1"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a24e33b7c285d5ffd621835225c771874fd1c482b7c8f242c30085840f5c3d7f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "d79ebdf8a31e8c04bbd0ec4c480cf1e6fca6e656274c348a3c4ffa190f256288"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "a917ea182b12869cf1061b0d1138e0c7aae959fcc361406e7fbbf866b3c11dd3"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-27T14:53:40.618160325Z | 2026-12-27T15:53:40.618160325Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-27T14:44:25.123Z. Fetched UTC: 2026-12-27T14:53:41.941676707Z. Reference-only from 2026-12-27T15:44:25.123Z; no immediate purchase advice from 2026-12-27T17:44:25.123Z. Evaluate against the reader's current clock.

Rows: 93; listed: 72; listed at this observation: 72; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 999999 | 25 | unknown | unknown | 2026-12-27T14:44:25.123Z | listed |
| 610511015 | Wrathful Ego | 2800000 | 28 | unknown | unknown | 2026-12-27T14:44:25.123Z | listed |
| 610511013 | Wrathful Mind | 2000000 | 26 | unknown | unknown | 2026-12-27T14:44:25.123Z | listed |
| 610511014 | Wrathful Will | 2488888 | 26 | unknown | unknown | 2026-12-27T14:44:25.123Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 899998 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 75000000 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1680 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 139800 | 4 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 1188 | 1 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 145000 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 120000 | 2 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1400000 | 2 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 6800 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15000 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 2900 | 1 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
