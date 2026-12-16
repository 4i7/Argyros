---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T09:44:23.781Z"
x-argyros-observed-at: "2026-12-16T08:44:23.781Z"
x-argyros-expired-after: "2026-12-16T11:44:23.781Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "a41f28faaef327b5d62280e9b0205de36cc684ad9ed21201cc11e450099f5afa"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "dc02d9c3390af78d331951fb5c388ef19d84151adb345932e978afb1eac87c41"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "471a0be8aa1bda42aa715e749ba5ecc5d5bec328e1738432945c22877f1977a6"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "d7174ba8f2e9b84a7f3290349bad5ea3a93b71a484ce718af3e910d1d075f3c2"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T09:02:23.403504578Z | 2026-12-16T10:02:23.403504578Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T08:44:23.781Z. Fetched UTC: 2026-12-16T09:02:25.003072916Z. Reference-only from 2026-12-16T09:44:23.781Z; no immediate purchase advice from 2026-12-16T11:44:23.781Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 970000 | 43 | unknown | unknown | 2026-12-16T08:44:23.781Z | listed |
| 610511015 | Wrathful Ego | 4299999 | 40 | unknown | unknown | 2026-12-16T08:44:23.781Z | listed |
| 610511013 | Wrathful Mind | 3939971 | 21 | unknown | unknown | 2026-12-16T08:44:23.781Z | listed |
| 610511014 | Wrathful Will | 3099995 | 60 | unknown | unknown | 2026-12-16T08:44:23.781Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999999 | 4 |
| 610680050 | Ohkra | thin\_listing\_risk | 5299 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 9500 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 25000 | 1 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 34500 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 58000 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 100 | 2 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 5000 | 3 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 3500 | 2 |
| 610740010 | Ruby Powder | thin\_listing\_risk | 2480 | 3 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
