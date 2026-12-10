---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-10T09:44:25.637Z"
x-argyros-observed-at: "2026-12-10T08:44:25.637Z"
x-argyros-expired-after: "2026-12-10T11:44:25.637Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2646e0c9d4812da337fc0eebe0840fb779dbd5f1479d280cf377b32fde90d14d"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a737db7b4eae4b36b0387147b4ac77abbe43511fe53b295937457f62a3dbfc7d"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "f4217172f9d6bf657caa48056dbaa3b0da1320ba702da9db69c4a3c293527d76"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "bdcfbd7da18a905d06c0e77a01c8283ad632959c5d300c4f63eb70e5b1264810"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-10T09:02:27.224842209Z | 2026-12-10T10:02:27.224842209Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-10T08:44:25.637Z. Fetched UTC: 2026-12-10T09:02:28.489459511Z. Reference-only from 2026-12-10T09:44:25.637Z; no immediate purchase advice from 2026-12-10T11:44:25.637Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 880000 | 18 | unknown | unknown | 2026-12-10T08:44:25.637Z | listed |
| 610511015 | Wrathful Ego | 4850000 | 53 | unknown | unknown | 2026-12-10T08:44:25.637Z | listed |
| 610511013 | Wrathful Mind | 4600000 | 64 | unknown | unknown | 2026-12-10T08:44:25.637Z | listed |
| 610511014 | Wrathful Will | 3990000 | 36 | unknown | unknown | 2026-12-10T08:44:25.637Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 24000 | 3 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 500000 | 3 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7200 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 944999 | 3 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 8300 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 6000 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 3988 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 2600000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 2 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 4800 | 2 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9500 | 1 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 5500 | 2 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
