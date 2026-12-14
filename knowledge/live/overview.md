---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-14T15:44:23.923Z"
x-argyros-observed-at: "2026-12-14T14:44:23.923Z"
x-argyros-expired-after: "2026-12-14T17:44:23.923Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "6fa3ee35c8cae5954ee45c69014d0163d889c9cf4a9e860a7bf87d07d728420a"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "c4e65c83d0e983190beaa526b90a5d23c14354fa72ef60cab77d1725688be7bd"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "cdbd35c3fef69110267a153b0785ff8653b4857e341f6880ff99b645650af981"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "4ec4ccd020266824bb232eec7badecbebfb41139b3b97c6d99c7f16af30c6a23"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-14T15:02:27.122611607Z | 2026-12-14T16:02:27.122611607Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-14T14:44:23.923Z. Fetched UTC: 2026-12-14T15:02:28.302954731Z. Reference-only from 2026-12-14T15:44:23.923Z; no immediate purchase advice from 2026-12-14T17:44:23.923Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 940000 | 48 | unknown | unknown | 2026-12-14T14:44:23.923Z | listed |
| 610511015 | Wrathful Ego | 4299999 | 47 | unknown | unknown | 2026-12-14T14:44:23.923Z | listed |
| 610511013 | Wrathful Mind | 3800000 | 53 | unknown | unknown | 2026-12-14T14:44:23.923Z | listed |
| 610511014 | Wrathful Will | 3000000 | 69 | unknown | unknown | 2026-12-14T14:44:23.923Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 940000 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 13000 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9999 | 1 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 60000 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 3 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 3500 | 3 |
| 610740010 | Ruby Powder | thin\_listing\_risk | 2480 | 3 |

Showing up to 12 of 11 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
