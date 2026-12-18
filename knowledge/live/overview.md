---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T10:44:22.94Z"
x-argyros-observed-at: "2026-12-18T09:44:22.94Z"
x-argyros-expired-after: "2026-12-18T12:44:22.94Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "df2f23eb5726a506931e0fe1d4e79b7d5ce1906f2e9d2a828e468fc35c6102ee"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2a0847348831034350487fca982a5a196fc1b1226f8a576f2527febfa5470505"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "2d5d2f59e084c43550e9eafd543151f0c855f2fbf99e9d12c63f2d87f4d24b12"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "878a682c879509150665a3e279311b8d6616603669c5d29502de86ff9b19ff74"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T10:02:29.178430814Z | 2026-12-18T11:02:29.178430814Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T09:44:22.94Z. Fetched UTC: 2026-12-18T10:02:30.969113067Z. Reference-only from 2026-12-18T10:44:22.94Z; no immediate purchase advice from 2026-12-18T12:44:22.94Z. Evaluate against the reader's current clock.

Rows: 92; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 935000 | 29 | 0 | 3600 | 2026-12-18T09:44:22.94Z | listed |
| 610511015 | Wrathful Ego | 4111109 | 31 | 2.7777506944376738 | 3600 | 2026-12-18T09:44:22.94Z | listed |
| 610511013 | Wrathful Mind | 3180000 | 54 | 0 | 3600 | 2026-12-18T09:44:22.94Z | listed |
| 610511014 | Wrathful Will | 3555500 | 42 | 1.5857433102123744 | 3600 | 2026-12-18T09:44:22.94Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 40000 | 15 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 900000 | 25 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 169999 | 3 |
| 610670043 | Azpha | thin\_listing\_risk | 6249 | 4 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 68000000 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 150000 | 4 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 2500 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 9600 | 2 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 190000 | 3 |
| 610670044 | Calendula | thin\_listing\_risk | 5200 | 4 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 3 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
