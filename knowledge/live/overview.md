---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-27T12:44:25.857Z"
x-argyros-observed-at: "2026-12-27T11:44:25.857Z"
x-argyros-expired-after: "2026-12-27T14:44:25.857Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "4531e54b5479774370ed090a7faf3b148c941eb4ea5455b03775f590403437d8"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "4deb48d55bcca2d084cc2f6d174e5cab8d1746abacecbf94a5c10dba443f3e2e"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "dc783d69d86c761165c73f739b4463b80e5aa4da917dc134b29601bc4637f54e"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "70de58a8740f98156dc27e8b99514933b1b5c3f485fbb26029fea7aa991d96e9"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-27T12:03:16.004011504Z | 2026-12-27T13:03:16.004011504Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-27T11:44:25.857Z. Fetched UTC: 2026-12-27T12:03:17.474437497Z. Reference-only from 2026-12-27T12:44:25.857Z; no immediate purchase advice from 2026-12-27T14:44:25.857Z. Evaluate against the reader's current clock.

Rows: 93; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 50 | unknown | unknown | 2026-12-27T11:44:25.857Z | listed |
| 610511015 | Wrathful Ego | 2900000 | 29 | unknown | unknown | 2026-12-27T11:44:25.857Z | listed |
| 610511013 | Wrathful Mind | 2000000 | 19 | unknown | unknown | 2026-12-27T11:44:25.857Z | listed |
| 610511014 | Wrathful Will | 2399980 | 25 | unknown | unknown | 2026-12-27T11:44:25.857Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 899998 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 75000000 | 3 |
| 610512002 | Soft Balaur Meat | thin\_listing\_risk | 16990 | 4 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 58888 | 4 |
| 610530011 | Raw Leather | thin\_listing\_risk | 140000 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1680 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 979000 | 4 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 4500 | 1 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 200000 | 2 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 170000 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 190000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1020000 | 4 |

Showing up to 12 of 24 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
