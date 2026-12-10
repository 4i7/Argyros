---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-10T11:44:23.873Z"
x-argyros-observed-at: "2026-12-10T10:44:23.873Z"
x-argyros-expired-after: "2026-12-10T13:44:23.873Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2eef396b9240933db0ebfdb93a8e8d8745e00201987f9f7dfdd58df7bd820816"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "dcd56f6d4e1a277d752aa7e5ae0ec62761c37c179b7c8b99451230188a5b7225"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "bee65ced5e7e9ce6bff9506cd7974093c06081cd1baae4d3fbd17211298b1239"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "5744908ce84da9e46be6c78b223181e287f8c7664f4549b391aaa6a1cdabfb9d"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-10T11:02:35.903678372Z | 2026-12-10T12:02:35.903678372Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-10T10:44:23.873Z. Fetched UTC: 2026-12-10T11:02:37.019315448Z. Reference-only from 2026-12-10T11:44:23.873Z; no immediate purchase advice from 2026-12-10T13:44:23.873Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 869998 | 21 | unknown | unknown | 2026-12-10T10:44:23.873Z | listed |
| 610511015 | Wrathful Ego | 4800000 | 60 | unknown | unknown | 2026-12-10T10:44:23.873Z | listed |
| 610511013 | Wrathful Mind | 4490000 | 75 | unknown | unknown | 2026-12-10T10:44:23.873Z | listed |
| 610511014 | Wrathful Will | 3799999 | 48 | unknown | unknown | 2026-12-10T10:44:23.873Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 450000 | 4 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 488 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 167000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 944999 | 4 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 6000 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 2600000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 2 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 4800 | 4 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9500 | 1 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 5500 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 52000 | 1 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
