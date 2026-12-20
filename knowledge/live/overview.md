---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T19:44:25.259Z"
x-argyros-observed-at: "2026-12-20T18:44:25.259Z"
x-argyros-expired-after: "2026-12-20T21:44:25.259Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "ea5aab513286d8d499c1e2a4c79e39e982b894cad717ac51566c951cd2637e9a"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "7c3d1cd3b98154106c448efb3ffd62e6e7e40f2860f439f1f4dc0790c698516c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "f92bb2e465ac455a76aa19d354b7a6af7dafe6e1b9b8832298cc8240da5945db"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "37496516450456bf5cc42ed9f7fc02e01f8aba3b074e403cad7446602e4d1d7c"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T18:56:38.1286476Z | 2026-12-20T19:56:38.1286476Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T18:44:25.259Z. Fetched UTC: 2026-12-20T18:56:39.854754868Z. Reference-only from 2026-12-20T19:44:25.259Z; no immediate purchase advice from 2026-12-20T21:44:25.259Z. Evaluate against the reader's current clock.

Rows: 92; listed: 64; listed at this observation: 64; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 58 | unknown | unknown | 2026-12-20T18:44:25.259Z | listed |
| 610511015 | Wrathful Ego | 3299990 | 49 | unknown | unknown | 2026-12-20T18:44:25.259Z | listed |
| 610511013 | Wrathful Mind | 2900000 | 46 | unknown | unknown | 2026-12-20T18:44:25.259Z | listed |
| 610511014 | Wrathful Will | 3149966 | 38 | unknown | unknown | 2026-12-20T18:44:25.259Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530011 | Raw Leather | thin\_listing\_risk | 8885 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 8000 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 5200 | 4 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 16000 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 4 |
| 610680054 | Pujery | thin\_listing\_risk | 5890 | 4 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 9000 | 3 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 17000 | 1 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9500 | 2 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 11111 | 1 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
