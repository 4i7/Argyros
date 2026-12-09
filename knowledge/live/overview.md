---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-09T11:44:25.855Z"
x-argyros-observed-at: "2026-12-09T10:44:25.855Z"
x-argyros-expired-after: "2026-12-09T13:44:25.855Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "f6f0bcb7661d959e0ff9d9c391d03fe8425109a81a71d964710be8c22791848a"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "68cb0925e79a021b3a1577bdd5fc72fa7b120006615d0df8923448fab936a6a4"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "67ea91c788e860fee47e32e930b740489704440a9ac0a3e0620d788f0d72d671"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "692de3079ef3c50ffdd1cd8c2f0db68891f6712f5dc39b6ce7ba7d1e2edc61f7"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-09T11:02:30.043731204Z | 2026-12-09T12:02:30.043731204Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-09T10:44:25.855Z. Fetched UTC: 2026-12-09T11:02:31.237373249Z. Reference-only from 2026-12-09T11:44:25.855Z; no immediate purchase advice from 2026-12-09T13:44:25.855Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 849990 | 59 | unknown | unknown | 2026-12-09T10:44:25.855Z | listed |
| 610511015 | Wrathful Ego | 5550000 | 16 | unknown | unknown | 2026-12-09T10:44:25.855Z | listed |
| 610511013 | Wrathful Mind | 4899990 | 12 | unknown | unknown | 2026-12-09T10:44:25.855Z | listed |
| 610511014 | Wrathful Will | 3285000 | 19 | unknown | unknown | 2026-12-09T10:44:25.855Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 14999 | 3 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 350000 | 4 |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 319999 | 4 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7200 | 3 |
| 610530014 | Spiritstone | thin\_listing\_risk | 650 | 1 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 180000 | 4 |
| 610680050 | Ohkra | thin\_listing\_risk | 4100 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33332 | 2 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 4 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 48999 | 4 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 5800 | 3 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 43999 | 4 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
