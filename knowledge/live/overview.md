---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-28T03:44:25.391Z"
x-argyros-observed-at: "2026-12-28T02:44:25.391Z"
x-argyros-expired-after: "2026-12-28T05:44:25.391Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "3d768b7037e86e5a1241af8b66cfd2ea602c4e17add857a70778b20a769b9c38"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "f24c711cb1ea311d5e3b4a8a46632f5f79e4f96b80fcfe62eab6676b08bc6e29"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "fb2a941d2a5911cb4abdeefa50f0d3cc7d49f5960a683845b655f18af59a3d91"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "35e4dd0995ae42b7ccbb5b749705eb442e7a6c53cac63d15c6ead283a4cfa555"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-28T02:48:23.521025717Z | 2026-12-28T03:48:23.521025717Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-28T02:44:25.391Z. Fetched UTC: 2026-12-28T02:48:24.858348955Z. Reference-only from 2026-12-28T03:44:25.391Z; no immediate purchase advice from 2026-12-28T05:44:25.391Z. Evaluate against the reader's current clock.

Rows: 93; listed: 76; listed at this observation: 76; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1080000 | 22 | 0.9345794392523364 | 3600 | 2026-12-28T02:44:25.391Z | listed |
| 610511015 | Wrathful Ego | 2840000 | 7 | -0.3508771929824561 | 3600 | 2026-12-28T02:44:25.391Z | listed |
| 610511013 | Wrathful Mind | 2179000 | 10 | 3.76195417235913 | 3600 | 2026-12-28T02:44:25.391Z | listed |
| 610511014 | Wrathful Will | 2400000 | 23 | -4 | 3600 | 2026-12-28T02:44:25.391Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 455550 | 33 |
| 610680053 | Conide | ask\_rise\_watch | 5000 | 8 |
| 610740001 | Spiritstone Powder | ask\_drop\_watch | 1680 | 7 |
| 610530008 | Artisan's Refining Stone | ask\_drop\_watch | 650000 | 44 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 1900 | 3 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 14000 | 2 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 554000 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 97999999 | 1 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 74000 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 8500 | 4 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 190000 | 1 |

Showing up to 12 of 29 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
