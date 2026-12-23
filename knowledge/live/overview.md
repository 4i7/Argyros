---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-23T17:44:24.37Z"
x-argyros-observed-at: "2026-12-23T16:44:24.37Z"
x-argyros-expired-after: "2026-12-23T19:44:24.37Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "123c6c2b7b5015fb112b7544c30a73c16e8d28acaa255e875d48de4752114f89"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "0411bcf8023f302d4cd50ca2a7a078695295a795a9169c972e593754abe19cf8"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "6562928cb18fe097930cb3e05dcb8c9a79e033843ce42e1390218bce6b27e571"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "8f4ade7883b93ea8bb0f3d5967529a62049ce36d5e2b3b24b37bd0db411ad489"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-23T17:33:24.759347113Z | 2026-12-23T18:33:24.759347113Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-23T16:44:24.37Z. Fetched UTC: 2026-12-23T17:33:26.133505477Z. Reference-only from 2026-12-23T17:44:24.37Z; no immediate purchase advice from 2026-12-23T19:44:24.37Z. Evaluate against the reader's current clock.

Rows: 93; listed: 75; listed at this observation: 75; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 980000 | 3 | unknown | unknown | 2026-12-23T16:44:24.37Z | listed |
| 610511015 | Wrathful Ego | 3289999 | 29 | unknown | unknown | 2026-12-23T16:44:24.37Z | listed |
| 610511013 | Wrathful Mind | 2600000 | 67 | unknown | unknown | 2026-12-23T16:44:24.37Z | listed |
| 610511014 | Wrathful Will | 2699995 | 49 | unknown | unknown | 2026-12-23T16:44:24.37Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 40000 | 3 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 590000 | 1 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 580000 | 4 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 699999 | 1 |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 800000 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 100000000 | 1 |
| 610530011 | Raw Leather | thin\_listing\_risk | 8878 | 3 |
| 610610016 | Radiant Odyle | thin\_listing\_risk | 980000 | 3 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 980000 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 190000 | 4 |

Showing up to 12 of 32 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
