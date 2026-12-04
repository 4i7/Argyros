---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-04T10:10:53.838Z"
x-argyros-observed-at: "2026-12-04T09:10:53.838Z"
x-argyros-expired-after: "2026-12-04T12:10:53.838Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b86fee7b0ece708f489366b01f4743e608ad9b22808385922a5c8edc5e90f18f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2fe8ca1ff8b9b72b52a36520d51af3b86482ed202df9d5dbf625163894bb51a3"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1c7e529ccbcfe9647445bb833a3a18db375acac1d8d82fb3fa4f4854b3bb9d16"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "1ddb8570d5fbeaa0e85c5dbe227589c0db87a4a78fdd0274fd908791e5f516bb"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-04T09:18:15.642946185Z | 2026-12-04T10:18:15.642946185Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-04T09:10:53.838Z. Fetched UTC: 2026-12-04T09:18:17.603734163Z. Reference-only from 2026-12-04T10:10:53.838Z; no immediate purchase advice from 2026-12-04T12:10:53.838Z. Evaluate against the reader's current clock.

Rows: 87; listed: 78; listed at this observation: 78; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 794999 | 22 | unknown | unknown | 2026-12-04T09:10:53.838Z | listed |
| 610511015 | Wrathful Ego | 4500000 | 56 | unknown | unknown | 2026-12-04T09:10:53.838Z | listed |
| 610511013 | Wrathful Mind | 4111111 | 59 | unknown | unknown | 2026-12-04T09:10:53.838Z | listed |
| 610511014 | Wrathful Will | 3400000 | 53 | unknown | unknown | 2026-12-04T09:10:53.838Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 494 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 2 |
| 610650015 | Pure Yggdrasil Log | thin\_listing\_risk | 500 | 2 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 140000 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 350000 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 4500 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 209999 | 2 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 1200000 | 1 |
| 610670043 | Azpha | thin\_listing\_risk | 5000 | 4 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 2 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 5200 | 1 |

Showing up to 12 of 28 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
