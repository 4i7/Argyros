---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-15T04:44:25.061Z"
x-argyros-observed-at: "2026-12-15T03:44:25.061Z"
x-argyros-expired-after: "2026-12-15T06:44:25.061Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "0e37aafc3c7507814e1513e3d8e42b209282f7d4ffe82288ad52a158db629dca"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "d25d0e7f37d5a0843599f6be3550651dfed8567aeee07f15747923be6bc34827"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "edd3b8ed9216870e662824d16b532ee73faa04fd548f22bb690d35ed73a55039"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "3c1c261a05d95f01849f440df5b8f72ed5f94b8491de3df0f9b55cbdc94cb21f"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-15T04:02:18.303133889Z | 2026-12-15T05:02:18.303133889Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-15T03:44:25.061Z. Fetched UTC: 2026-12-15T04:02:19.401234971Z. Reference-only from 2026-12-15T04:44:25.061Z; no immediate purchase advice from 2026-12-15T06:44:25.061Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 924990 | 66 | unknown | unknown | 2026-12-15T03:44:25.061Z | listed |
| 610511015 | Wrathful Ego | 4440000 | 40 | unknown | unknown | 2026-12-15T03:44:25.061Z | listed |
| 610511013 | Wrathful Mind | 3580000 | 80 | unknown | unknown | 2026-12-15T03:44:25.061Z | listed |
| 610511014 | Wrathful Will | 3033333 | 64 | unknown | unknown | 2026-12-15T03:44:25.061Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 500000 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 190000 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9999 | 2 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 8900 | 1 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 59999 | 3 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 3 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 3999 | 2 |
| 610740010 | Ruby Powder | thin\_listing\_risk | 2480 | 3 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
