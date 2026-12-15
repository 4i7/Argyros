---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-15T09:44:23.763Z"
x-argyros-observed-at: "2026-12-15T08:44:23.763Z"
x-argyros-expired-after: "2026-12-15T11:44:23.763Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "f6eb487e161e85c1c56238cef671847cca230b275f260517d831355c2b1a4447"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "64b5401464cac1d5cde7dcfe7f4c83b6e02c09405492d57e3fd56789d193df1d"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "2ac8a85f3f7cc7bdb129c71249ff480ae7d390421a92ac7d64821099aa4b83a7"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "b6718bd9f9cd4260e45469f87824c7bf617312ad2c756d72e43efe44b0c770b8"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-15T09:02:29.298700273Z | 2026-12-15T10:02:29.298700273Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-15T08:44:23.763Z. Fetched UTC: 2026-12-15T09:02:30.278452813Z. Reference-only from 2026-12-15T09:44:23.763Z; no immediate purchase advice from 2026-12-15T11:44:23.763Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 68 | 0 | 3598 | 2026-12-15T08:44:23.763Z | listed |
| 610511015 | Wrathful Ego | 4310000 | 46 | 0 | 3598 | 2026-12-15T08:44:23.763Z | listed |
| 610511013 | Wrathful Mind | 3799999 | 60 | -2.5641032215649284 | 3598 | 2026-12-15T08:44:23.763Z | listed |
| 610511014 | Wrathful Will | 3100000 | 64 | -1.8578933955111068 | 3598 | 2026-12-15T08:44:23.763Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530011 | Raw Leather | ask\_rise\_watch | 7695 | 12 |
| 610660025 | Sapphire Gemstone | ask\_rise\_watch | 3800 | 9 |
| 610512002 | Soft Balaur Meat | ask\_drop\_watch | 15000 | 23 |
| 610680049 | Morfa | ask\_rise\_watch | 4500 | 7 |
| 610660027 | Ruby Gemstone | ask\_rise\_watch | 2000 | 17 |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 149996 | 31 |
| 602460001 | Sealed Black Fragment Wings | ask\_rise\_watch | 399999 | 13 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 1499 | 1 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 3998 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
