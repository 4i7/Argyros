---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-09T22:44:24.257Z"
x-argyros-observed-at: "2026-12-09T21:44:24.257Z"
x-argyros-expired-after: "2026-12-10T00:44:24.257Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "3c24badba2da7b9312bd22a9d5483eb59b0a89b13b598974285281292dea0998"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "c875694749ad6e9997ebdc70dafafea2a2489f9072746aec649b746ef076f9fa"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "b7aaac0e744f95dfc8d27f9179d236acd405db28421751bad838ab6ae60fd8b6"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "18af9c20e003ad20bece4eb2eff28f9813d197913b6f2008df0e1b286f43045e"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-09T22:02:33.864185304Z | 2026-12-09T23:02:33.864185304Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-09T21:44:24.257Z. Fetched UTC: 2026-12-09T22:02:35.079275319Z. Reference-only from 2026-12-09T22:44:24.257Z; no immediate purchase advice from 2026-12-10T00:44:24.257Z. Evaluate against the reader's current clock.

Rows: 87; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 850000 | 41 | unknown | unknown | 2026-12-09T21:44:24.257Z | listed |
| 610511015 | Wrathful Ego | 5149799 | 48 | unknown | unknown | 2026-12-09T21:44:24.257Z | listed |
| 610511013 | Wrathful Mind | 4600000 | 31 | unknown | unknown | 2026-12-09T21:44:24.257Z | listed |
| 610511014 | Wrathful Will | 3999999 | 45 | unknown | unknown | 2026-12-09T21:44:24.257Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 499989 | 3 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 320000 | 3 |
| 610530011 | Raw Leather | thin\_listing\_risk | 998 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 100 | 4 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 488 | 1 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 400 | 4 |
| 610680049 | Morfa | thin\_listing\_risk | 6666 | 4 |
| 610680050 | Ohkra | thin\_listing\_risk | 5500 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 3988 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33332 | 3 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 4 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 48999 | 1 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
