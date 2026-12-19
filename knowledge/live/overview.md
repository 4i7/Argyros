---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T02:44:23.544Z"
x-argyros-observed-at: "2026-12-19T01:44:23.544Z"
x-argyros-expired-after: "2026-12-19T04:44:23.544Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "170846fa646301f0d5b888f11936b87091096fb63c62ff3689384078449a622f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a5277c49ea6adf22e661c54990d71e2e6acd563075a7ad52796ff159c7cb5ae7"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "8b50d83a5034278f92dc5a4d804c4cb7f1f2c7ba1ca455c2dd12040e8954f211"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "569357e3c2966ad5d9bf251a8faa9e9ad80bc4204d57950dd4464d94986b8a95"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T02:07:30.760434505Z | 2026-12-19T03:07:30.760434505Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T01:44:23.544Z. Fetched UTC: 2026-12-19T02:07:31.964800739Z. Reference-only from 2026-12-19T02:44:23.544Z; no immediate purchase advice from 2026-12-19T04:44:23.544Z. Evaluate against the reader's current clock.

Rows: 92; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 940000 | 49 | -0.21231422505307856 | 3600 | 2026-12-19T01:44:23.544Z | listed |
| 610511015 | Wrathful Ego | 3880000 | 63 | 0 | 3600 | 2026-12-19T01:44:23.544Z | listed |
| 610511013 | Wrathful Mind | 3119997 | 44 | -0.00006410258464826431 | 3600 | 2026-12-19T01:44:23.544Z | listed |
| 610511014 | Wrathful Will | 2800000 | 47 | -6.666666666666667 | 3600 | 2026-12-19T01:44:23.544Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 64998 | 22 |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 230000 | 5 |
| 610530001 | Refining Stone | ask\_drop\_watch | 498 | 32 |
| 610660034 | Radiant Sapphire Gemstone | ask\_rise\_watch | 1200000 | 15 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1180000 | 2 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 577777 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49799998 | 1 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 450000 | 3 |
| 610530011 | Raw Leather | thin\_listing\_risk | 6998 | 4 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 950000 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 180000 | 2 |

Showing up to 12 of 26 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
