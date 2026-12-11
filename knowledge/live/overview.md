---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-11T11:44:23.869Z"
x-argyros-observed-at: "2026-12-11T10:44:23.869Z"
x-argyros-expired-after: "2026-12-11T13:44:23.869Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "1d9413a3413281d1a7867c9473780b019cd374c465d7a4481a78bbabc1cb6e63"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "d1c4c34a2dfac48de0aa11170052488a0f0ea080f4ff191614e9a5149a43329d"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c4dd1d7d9a1b4f978b7fa1468968fce705645992ce17cd323fbf9db1f8afd4d5"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "16f518c5c8460942572b2fdff4a60b836cb4e3a2224509f0a4146041b0660087"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-11T11:02:12.517620141Z | 2026-12-11T12:02:12.517620141Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-11T10:44:23.869Z. Fetched UTC: 2026-12-11T11:02:13.415857257Z. Reference-only from 2026-12-11T11:44:23.869Z; no immediate purchase advice from 2026-12-11T13:44:23.869Z. Evaluate against the reader's current clock.

Rows: 87; listed: 61; listed at this observation: 61; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 855555 | 33 | unknown | unknown | 2026-12-11T10:44:23.869Z | listed |
| 610511015 | Wrathful Ego | 4666666 | 83 | unknown | unknown | 2026-12-11T10:44:23.869Z | listed |
| 610511013 | Wrathful Mind | 4299998 | 53 | unknown | unknown | 2026-12-11T10:44:23.869Z | listed |
| 610511014 | Wrathful Will | 3650000 | 60 | unknown | unknown | 2026-12-11T10:44:23.869Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 1400 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610680050 | Ohkra | thin\_listing\_risk | 5500 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 6000 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 55000 | 4 |
| 610720011 | Strong Leather | thin\_listing\_risk | 25000 | 2 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 14500 | 4 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 1900 | 4 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 4200 | 3 |

Showing up to 12 of 11 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
