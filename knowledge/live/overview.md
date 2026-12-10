---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-10T05:44:24.951Z"
x-argyros-observed-at: "2026-12-10T04:44:24.951Z"
x-argyros-expired-after: "2026-12-10T07:44:24.951Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c071a674de3694502b178c21efb33f728586d611e44445ce135b7189dec2b345"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "c2eb51869aa90be23fb01fb60ef4a6f7d4ab08e502fcfc2aa7a5fb092abd728f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1a2ca4ee33b194dd1823851332c396bdbc7382b351e85d82c6a5f69dfebbd981"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "c932d8d68800c787631991f552d225ddbe7ad3b5fe416de6bfb72facdd252649"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-10T05:02:32.195277128Z | 2026-12-10T06:02:32.195277128Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-10T04:44:24.951Z. Fetched UTC: 2026-12-10T05:02:33.314048561Z. Reference-only from 2026-12-10T05:44:24.951Z; no immediate purchase advice from 2026-12-10T07:44:24.951Z. Evaluate against the reader's current clock.

Rows: 87; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 849900 | 29 | unknown | unknown | 2026-12-10T04:44:24.951Z | listed |
| 610511015 | Wrathful Ego | 4999989 | 43 | unknown | unknown | 2026-12-10T04:44:24.951Z | listed |
| 610511013 | Wrathful Mind | 4600000 | 39 | unknown | unknown | 2026-12-10T04:44:24.951Z | listed |
| 610511014 | Wrathful Will | 3878000 | 25 | unknown | unknown | 2026-12-10T04:44:24.951Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 499986 | 4 |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 400000 | 4 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 400 | 1 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 979995 | 4 |
| 610680049 | Morfa | thin\_listing\_risk | 6666 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 3988 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 4 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 5000 | 1 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9500 | 1 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 5800 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 49995 | 3 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 800 | 1 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
