---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T15:44:23.752Z"
x-argyros-observed-at: "2026-12-19T14:44:23.752Z"
x-argyros-expired-after: "2026-12-19T17:44:23.752Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "a695dda14e23c5a6128cb9c4d32d0cf5da4437b1cd83a508c325f31c0efff479"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2e370749612a4b8bad3679b133afda01ea8a15c05a67d097b826e1fb2e156246"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "335fc1697902e4056c1faadb6c596f293073357cab649be1a0c59f327ebb37d4"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "43f511e2528ac6856d6804ef254b3972fb113e8eb3bb18a2c3dbe7f6a8f57460"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T15:02:31.040746252Z | 2026-12-19T16:02:31.040746252Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T14:44:23.752Z. Fetched UTC: 2026-12-19T15:02:32.232789393Z. Reference-only from 2026-12-19T15:44:23.752Z; no immediate purchase advice from 2026-12-19T17:44:23.752Z. Evaluate against the reader's current clock.

Rows: 92; listed: 64; listed at this observation: 64; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1000000 | 9 | 11.11111111111111 | 3599 | 2026-12-19T14:44:23.752Z | listed |
| 610511015 | Wrathful Ego | 3844444 | 58 | 0.8746268476567594 | 3599 | 2026-12-19T14:44:23.752Z | listed |
| 610511013 | Wrathful Mind | 2999999 | 51 | -1.639377049180328 | 3599 | 2026-12-19T14:44:23.752Z | listed |
| 610511014 | Wrathful Will | 3199999 | 23 | 3.225774193548387 | 3599 | 2026-12-19T14:44:23.752Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650012 | Asvata Log | ask\_drop\_watch | 5999 | 5 |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 50000 | 33 |
| 610650018 | Radiant Asvata Log | ask\_drop\_watch | 920000 | 5 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 477777 | 6 |
| 600590001 | Balaur's Essence | ask\_rise\_watch | 41111 | 7 |
| 610660034 | Radiant Sapphire Gemstone | ask\_drop\_watch | 999900 | 20 |
| 610610016 | Radiant Odyle | ask\_rise\_watch | 1000000 | 9 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 5500 | 3 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7000 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 3900 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49000000 | 2 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 1397 | 2 |

Showing up to 12 of 27 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
