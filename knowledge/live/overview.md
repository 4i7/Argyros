---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-06T13:44:23.867Z"
x-argyros-observed-at: "2026-12-06T12:44:23.867Z"
x-argyros-expired-after: "2026-12-06T15:44:23.867Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c41a59b3a3300687a0dc1a4537d3009822d67c92fbda516f9752d787ba6ec76a"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "4aa6248bb2d5282c39403b707470b42d9ed89d2b2b75167c63938d9736d4cb71"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "e2826e033ec0a48460dc6ecbca2eae790ee04166bb7772de0905188f3c837355"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "aa5f77fef583ebd71245d169b976ee486b7a647aa9c5d925dc2841054ad041d2"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-06T13:44:57.875643194Z | 2026-12-06T14:44:57.875643194Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-06T12:44:23.867Z. Fetched UTC: 2026-12-06T13:44:58.575224514Z. Reference-only from 2026-12-06T13:44:23.867Z; no immediate purchase advice from 2026-12-06T15:44:23.867Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 8 | -1.075268817204301 | 3600 | 2026-12-06T12:44:23.867Z | listed |
| 610511015 | Wrathful Ego | 4955555 | 10 | 3.2407291666666667 | 3600 | 2026-12-06T12:44:23.867Z | listed |
| 610511013 | Wrathful Mind | 4199998 | 52 | 0 | 3600 | 2026-12-06T12:44:23.867Z | listed |
| 610511014 | Wrathful Will | 3540000 | 39 | -1.6666393518442644 | 3600 | 2026-12-06T12:44:23.867Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650014 | Fine Asvata Log | ask\_drop\_watch | 13499 | 16 |
| 602460006 | Sealed Dark Veil Wings | ask\_drop\_watch | 320000 | 17 |
| 610670044 | Calendula | ask\_rise\_watch | 5399 | 10 |
| 610660026 | Diamond Gemstone | ask\_drop\_watch | 3999 | 21 |
| 610610013 | Odyle | ask\_rise\_watch | 6900 | 22 |
| 610660029 | Fine Diamond Gemstone | ask\_drop\_watch | 9000 | 13 |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_drop\_watch | 350000 | 21 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 220000 | 22 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 170000 | 1 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 4300 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 910000 | 4 |
| 610650012 | Asvata Log | thin\_listing\_risk | 6498 | 3 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
