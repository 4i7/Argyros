---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-17T15:44:25.97Z"
x-argyros-observed-at: "2026-12-17T14:44:25.97Z"
x-argyros-expired-after: "2026-12-17T17:44:25.97Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "6cc3b945b3306cd62a18c2f5458acb37e544253a02dad62e6c2b9b8faba75617"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "6e6402d06912e2111dbc1258045f360846edee4cc02a8b1e332540a0178a431f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "adf92f42d8fa43ebec5692db94b26aba28283cf5d10e67d49d4413207a869223"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "aed63dcf71f17c2e8ff33f287f430cf1164e788ef106ccbeb372ffa4f9fbb997"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-17T15:27:29.871416778Z | 2026-12-17T16:27:29.871416778Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-17T14:44:25.97Z. Fetched UTC: 2026-12-17T15:27:31.249094383Z. Reference-only from 2026-12-17T15:44:25.97Z; no immediate purchase advice from 2026-12-17T17:44:25.97Z. Evaluate against the reader's current clock.

Rows: 92; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899999 | 47 | unknown | unknown | 2026-12-17T14:44:25.97Z | listed |
| 610511015 | Wrathful Ego | 4149999 | 30 | unknown | unknown | 2026-12-17T14:44:25.97Z | listed |
| 610511013 | Wrathful Mind | 3290000 | 52 | unknown | unknown | 2026-12-17T14:44:25.97Z | listed |
| 610511014 | Wrathful Will | 2000000 | 34 | unknown | unknown | 2026-12-17T14:44:25.97Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 78000000 | 1 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 53000 | 4 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 18000 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 149999 | 3 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 6800 | 2 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 6600 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 140000 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 200000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999998 | 4 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 2 |
| 610680053 | Conide | thin\_listing\_risk | 4100 | 4 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
