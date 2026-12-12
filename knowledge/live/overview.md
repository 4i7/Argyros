---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-12T00:44:25.552Z"
x-argyros-observed-at: "2026-12-11T23:44:25.552Z"
x-argyros-expired-after: "2026-12-12T02:44:25.552Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c0e63dc727b5b50d5bfacf5f68f6b208bd8817ff381ba7c08d7ccf53f2d213d7"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "8e0fb4e0c27a593216c80553568e8bce0344d2bd653418b5856a32dbbfb41989"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "f284009d2f6d80278ef8cd39eef16514398e671583efd45afc3b59cf99f13eac"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "f64af673f4681e85e527b39af73f69b98a90c05b57f8b2e5fc92a34254a0170a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-12T00:02:22.525583414Z | 2026-12-12T01:02:22.525583414Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-11T23:44:25.552Z. Fetched UTC: 2026-12-12T00:02:23.550667901Z. Reference-only from 2026-12-12T00:44:25.552Z; no immediate purchase advice from 2026-12-12T02:44:25.552Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 22 | unknown | unknown | 2026-12-11T23:44:25.552Z | listed |
| 610511015 | Wrathful Ego | 4688883 | 71 | unknown | unknown | 2026-12-11T23:44:25.552Z | listed |
| 610511013 | Wrathful Mind | 4275000 | 47 | unknown | unknown | 2026-12-11T23:44:25.552Z | listed |
| 610511014 | Wrathful Will | 3588888 | 63 | unknown | unknown | 2026-12-11T23:44:25.552Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 900000 | 2 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 12500 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 6000 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 20000 | 1 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 40000 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 77777 | 2 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 7500 | 2 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 249 | 4 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
