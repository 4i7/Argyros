---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T11:44:24.958Z"
x-argyros-observed-at: "2026-12-16T10:44:24.958Z"
x-argyros-expired-after: "2026-12-16T13:44:24.958Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "9ba699d02bcdf1bdc24dae1dc86d8dde029b11500df5c778c84ef314220b30f8"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "fb995328c93b246bb9fa3bb1fef19189a0251631a27c55ff34143071e5491174"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "56efbf0ffce73207249cff0f80525725fcc6964eec5d83903f8e514c8ab58cc7"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "9ba617e52eadd707f5218d7bd787c55cabec6d8296cd19a064d09d7bd72dc94d"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T11:02:28.069646987Z | 2026-12-16T12:02:28.069646987Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T10:44:24.958Z. Fetched UTC: 2026-12-16T11:02:29.197621163Z. Reference-only from 2026-12-16T11:44:24.958Z; no immediate purchase advice from 2026-12-16T13:44:24.958Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 970000 | 32 | 0 | 3600 | 2026-12-16T10:44:24.958Z | listed |
| 610511015 | Wrathful Ego | 4779980 | 33 | 11.162351433104984 | 3600 | 2026-12-16T10:44:24.958Z | listed |
| 610511013 | Wrathful Mind | 3800000 | 22 | -3.552589600278784 | 3600 | 2026-12-16T10:44:24.958Z | listed |
| 610511014 | Wrathful Will | 3158999 | 23 | 1.9033579086417882 | 3600 | 2026-12-16T10:44:24.958Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 1200000 | 8 |
| 610511015 | Wrathful Ego | ask\_rise\_watch | 4779980 | 33 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999999 | 4 |
| 610680050 | Ohkra | thin\_listing\_risk | 5299 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 9500 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 25000 | 1 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 34500 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 58000 | 2 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 100 | 2 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 5000 | 3 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 3500 | 2 |

Showing up to 12 of 13 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
