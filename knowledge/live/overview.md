---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-25T02:44:23.467Z"
x-argyros-observed-at: "2026-12-25T01:44:23.467Z"
x-argyros-expired-after: "2026-12-25T04:44:23.467Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b029cf9b25ed9aa8c1a6f4b25a697f7969f088fa0500c9c142c225271bd0ea61"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "0a9d200a2f74dc2a020d8ded48d6e97246b3156d3c3d9ec3c59ab408fa25606c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "11fd2da6637fe7f5b37dda4c6f941204af112b87d061e4214f6125e6365f83bd"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "e8327776f661bae4e1298c2e993dcab9d2e5b1d370feca577cb8d0933dd91444"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-25T01:46:09.534572844Z | 2026-12-25T02:46:09.534572844Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-25T01:44:23.467Z. Fetched UTC: 2026-12-25T01:46:10.881991937Z. Reference-only from 2026-12-25T02:44:23.467Z; no immediate purchase advice from 2026-12-25T04:44:23.467Z. Evaluate against the reader's current clock.

Rows: 93; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 919999 | 30 | unknown | unknown | 2026-12-25T01:44:23.467Z | listed |
| 610511015 | Wrathful Ego | 3055555 | 48 | unknown | unknown | 2026-12-25T01:44:23.467Z | listed |
| 610511013 | Wrathful Mind | 2300000 | 46 | unknown | unknown | 2026-12-25T01:44:23.467Z | listed |
| 610511014 | Wrathful Will | 2844444 | 45 | unknown | unknown | 2026-12-25T01:44:23.467Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1050000 | 3 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 599999 | 1 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 622222 | 4 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1780 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1000000 | 3 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 140000 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 160000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1149998 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 960000 | 3 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 8000 | 1 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
