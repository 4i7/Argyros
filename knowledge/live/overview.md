---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T18:44:25.973Z"
x-argyros-observed-at: "2026-12-16T17:44:25.973Z"
x-argyros-expired-after: "2026-12-16T20:44:25.973Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "755ab9b1bfc032c72f1d20d7207c1df6d954c3e77b53e3d6232b7966be8a148a"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2dfec1694026e8037e3a2c97cd28aee9e986aa37651f0f8f37b76ff4a4b0a3f7"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c25d188d7352c8743aa1f8990c56c817210c5fcba1ab6cab9c704deebb97e62f"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "01ed32c52fbad407acbd4d39a8bd4c5d3a54c55e9cbfa1cd1c116d69327926cb"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T18:02:26.638739885Z | 2026-12-16T19:02:26.638739885Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T17:44:25.973Z. Fetched UTC: 2026-12-16T18:02:27.720547183Z. Reference-only from 2026-12-16T18:44:25.973Z; no immediate purchase advice from 2026-12-16T20:44:25.973Z. Evaluate against the reader's current clock.

Rows: 91; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 93; accepted: 91; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 919999 | 17 | unknown | unknown | 2026-12-16T17:44:25.973Z | listed |
| 610511015 | Wrathful Ego | 4389985 | 30 | unknown | unknown | 2026-12-16T17:44:25.973Z | listed |
| 610511013 | Wrathful Mind | 3600000 | 33 | unknown | unknown | 2026-12-16T17:44:25.973Z | listed |
| 610511014 | Wrathful Will | 3158999 | 3 | unknown | unknown | 2026-12-16T17:44:25.973Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 397995 | 4 |
| 610511014 | Wrathful Will | thin\_listing\_risk | 3158999 | 3 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 299999 | 3 |
| 610620015 | Pure Orichalcum Ore | thin\_listing\_risk | 248000 | 3 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 1200000 | 1 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 10000 | 4 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 900000 | 3 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 980000 | 2 |
| 610670043 | Azpha | thin\_listing\_risk | 6399 | 2 |
| 610680050 | Ohkra | thin\_listing\_risk | 5100 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4599 | 2 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
