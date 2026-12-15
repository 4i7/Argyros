---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-15T02:44:22.197Z"
x-argyros-observed-at: "2026-12-15T01:44:22.197Z"
x-argyros-expired-after: "2026-12-15T04:44:22.197Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "40fec98f154b97b50e0fe523e90be0e8089d1ed7815b37ecd2f64944e92f7d04"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2a595a64b5cfd8e86baebbc3e5f4c16dbeb1218f3bdc1f08e9b52e4900f6e175"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "b1a0c6e65fc6fe714f8d27fed09a4de381e4cb8ffcd32509a6c57766bb30cb03"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "4f7841535facce612bbe1c098b5e1604bc42c9209c66b1e40a2ea2e2cf9accd0"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-15T02:02:19.402315536Z | 2026-12-15T03:02:19.402315536Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-15T01:44:22.197Z. Fetched UTC: 2026-12-15T02:02:20.359850733Z. Reference-only from 2026-12-15T02:44:22.197Z; no immediate purchase advice from 2026-12-15T04:44:22.197Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 929000 | 55 | -3.0271398747390394 | 3596 | 2026-12-15T01:44:22.197Z | listed |
| 610511015 | Wrathful Ego | 4399995 | 41 | -0.00011363636363636364 | 3596 | 2026-12-15T01:44:22.197Z | listed |
| 610511013 | Wrathful Mind | 3918800 | 74 | 0 | 3596 | 2026-12-15T01:44:22.197Z | listed |
| 610511014 | Wrathful Will | 3158695 | 56 | -0.0001582929686263336 | 3596 | 2026-12-15T01:44:22.197Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 21500 | 4 |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 500000 | 1 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 359990 | 3 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 3000 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 950000 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 190000 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 4443 | 3 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9999 | 2 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
