---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-21T16:44:26.623Z"
x-argyros-observed-at: "2026-12-21T15:44:26.623Z"
x-argyros-expired-after: "2026-12-21T18:44:26.623Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "0a513c810391e5cdecae461722b36671d1414739ae29e8f96d787eb960832f40"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "bcd7c8c6b3646166db7f9fa42242de6a2c1bfe096883c5d9cdd203ed602759f2"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "17314ddc96731a9f4bcdd76dab289794fe61eb0bfdc04b53558c7e2ad7035806"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "9966ecc02095932619abed5a331b1256a81a2a2ac0365e6edc2033da431b96b1"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-21T16:02:58.064146033Z | 2026-12-21T17:02:58.064146033Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-21T15:44:26.623Z. Fetched UTC: 2026-12-21T16:02:58.860333673Z. Reference-only from 2026-12-21T16:44:26.623Z; no immediate purchase advice from 2026-12-21T18:44:26.623Z. Evaluate against the reader's current clock.

Rows: 92; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 850000 | 94 | unknown | unknown | 2026-12-21T15:44:26.623Z | listed |
| 610511015 | Wrathful Ego | 3111109 | 99 | unknown | unknown | 2026-12-21T15:44:26.623Z | listed |
| 610511013 | Wrathful Mind | 2650000 | 53 | unknown | unknown | 2026-12-21T15:44:26.623Z | listed |
| 610511014 | Wrathful Will | 2999999 | 37 | unknown | unknown | 2026-12-21T15:44:26.623Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 600000 | 4 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 1993 | 3 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2497 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 1 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 15500 | 4 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 100000 | 1 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 110000 | 4 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 8000 | 1 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 110000 | 1 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 2500 | 1 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
