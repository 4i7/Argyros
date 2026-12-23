---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-23T22:44:23.957Z"
x-argyros-observed-at: "2026-12-23T21:44:23.957Z"
x-argyros-expired-after: "2026-12-24T00:44:23.957Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "069f674b47b5f2c8fdfe0ab0d2e2a0f13c523966bd52692d219593c1cb8c05e1"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "dd629a48e97ca4b1d3a13c17466060b13dc1df4aba19529413d6a40dfe913ce1"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "7affa36a4c9f58cd43cde910b16260eb6633fe2cbc68a9184baaa0c77e61b2eb"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "3b02a63ef22da9b16d4f8ce56c8a527fb708e10b8bd385a9e7313ad1197ee742"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-23T22:09:29.110723918Z | 2026-12-23T23:09:29.110723918Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-23T21:44:23.957Z. Fetched UTC: 2026-12-23T22:09:30.051992037Z. Reference-only from 2026-12-23T22:44:23.957Z; no immediate purchase advice from 2026-12-24T00:44:23.957Z. Evaluate against the reader's current clock.

Rows: 93; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 34 | -1.098901098901099 | 3598 | 2026-12-23T21:44:23.957Z | listed |
| 610511015 | Wrathful Ego | 2998888 | 33 | -0.037066666666666664 | 3598 | 2026-12-23T21:44:23.957Z | listed |
| 610511013 | Wrathful Mind | 2100000 | 77 | -14.285714285714286 | 3598 | 2026-12-23T21:44:23.957Z | listed |
| 610511014 | Wrathful Will | 2849999 | 35 | 0 | 3598 | 2026-12-23T21:44:23.957Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 170000 | 21 |
| 610730011 | Asvata Wood | ask\_drop\_watch | 14000 | 5 |
| 610511013 | Wrathful Mind | ask\_drop\_watch | 2100000 | 77 |
| 610650012 | Asvata Log | ask\_drop\_watch | 5500 | 28 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 900000 | 1 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 98000000 | 2 |
| 610530011 | Raw Leather | thin\_listing\_risk | 8880 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 2000 | 2 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 1 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5200 | 4 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15975 | 3 |

Showing up to 12 of 29 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
