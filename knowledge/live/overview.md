---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-10T02:44:25.966Z"
x-argyros-observed-at: "2026-12-10T01:44:25.966Z"
x-argyros-expired-after: "2026-12-10T04:44:25.966Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b1feafd5838601daa41c2ea93062727bc3b18a51498e82fde5ef8231244db292"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "d59cb28825632f8da537617565ad82c4ded2d4fa383e1f45824e00eaee3e8db5"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "9f34fc160704a3f01927ebf3acc7d40b9316a18ffa5cf5c3ecead00bf8f177f3"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "26733e831424b23e6a9e6bfe452d9809fd483a33eb408394000260b10c1acb72"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-10T01:48:49.14764237Z | 2026-12-10T02:48:49.14764237Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-10T01:44:25.966Z. Fetched UTC: 2026-12-10T01:48:50.167433244Z. Reference-only from 2026-12-10T02:44:25.966Z; no immediate purchase advice from 2026-12-10T04:44:25.966Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 833333 | 47 | unknown | unknown | 2026-12-10T01:44:25.966Z | listed |
| 610511015 | Wrathful Ego | 5000000 | 36 | unknown | unknown | 2026-12-10T01:44:25.966Z | listed |
| 610511013 | Wrathful Mind | 4799999 | 24 | unknown | unknown | 2026-12-10T01:44:25.966Z | listed |
| 610511014 | Wrathful Will | 4299999 | 21 | unknown | unknown | 2026-12-10T01:44:25.966Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 500000 | 2 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 10000900 | 2 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7200 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 6666 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 3988 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33332 | 3 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 4 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 5000 | 1 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9500 | 1 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 5800 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 49995 | 3 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 800 | 1 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
