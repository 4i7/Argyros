---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-10T16:44:25.795Z"
x-argyros-observed-at: "2026-12-10T15:44:25.795Z"
x-argyros-expired-after: "2026-12-10T18:44:25.795Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b22ac804413e4a5f34f2b0e24f164485bc79513586cc3e4e66f62bc51a028a68"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2c34fa655bde4a969c7085614644f8ee4a821bcbd05a3400ea57ebc65fec0e3d"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "e36336092192f0c5a3d52523cd2703bb9b77b0234105dbba31554854ab4d2013"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "e5c4efddf794beea60ec9b680a9a6c4bcf0ba20b71526cf93c4f29902d6d8e84"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-10T16:02:34.45146152Z | 2026-12-10T17:02:34.45146152Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-10T15:44:25.795Z. Fetched UTC: 2026-12-10T16:02:35.861101232Z. Reference-only from 2026-12-10T16:44:25.795Z; no immediate purchase advice from 2026-12-10T18:44:25.795Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 840000 | 32 | unknown | unknown | 2026-12-10T15:44:25.795Z | listed |
| 610511015 | Wrathful Ego | 4799995 | 42 | unknown | unknown | 2026-12-10T15:44:25.795Z | listed |
| 610511013 | Wrathful Mind | 4469969 | 73 | unknown | unknown | 2026-12-10T15:44:25.795Z | listed |
| 610511014 | Wrathful Will | 3944444 | 32 | unknown | unknown | 2026-12-10T15:44:25.795Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 411111 | 2 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 29997 | 4 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 488 | 2 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 899 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 945000 | 2 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 2 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 35000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 1 |
| 610720011 | Strong Leather | thin\_listing\_risk | 16500 | 4 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 4800 | 3 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
