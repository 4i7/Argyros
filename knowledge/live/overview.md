---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-07T20:44:23.844Z"
x-argyros-observed-at: "2026-12-07T19:44:23.844Z"
x-argyros-expired-after: "2026-12-07T22:44:23.844Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "d6b69d7bdea820a5eaa9d6caa74880353c8633a760bd20f6780c1b819629b620"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "ec3145d4585ef62ae3a7e180c061409045353b977f9b26b5ed6ba731080125e3"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "0fbd39ffaa2b7df2f3ea95ed0e1535acad345ae1bb1c802e1a94c2ec9182a5a2"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "2e308afd9648a7a81d12658925bd2155ca11bf9d5f4784b3080dd53b54cfc6fa"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-07T20:34:08.179139293Z | 2026-12-07T21:34:08.179139293Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-07T19:44:23.844Z. Fetched UTC: 2026-12-07T20:34:09.575571523Z. Reference-only from 2026-12-07T20:44:23.844Z; no immediate purchase advice from 2026-12-07T22:44:23.844Z. Evaluate against the reader's current clock.

Rows: 87; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 939999 | 31 | 6.818068181818182 | 3598 | 2026-12-07T19:44:23.844Z | listed |
| 610511015 | Wrathful Ego | 5100000 | 20 | -5.555555555555555 | 3598 | 2026-12-07T19:44:23.844Z | listed |
| 610511013 | Wrathful Mind | 4499000 | 11 | 0 | 3598 | 2026-12-07T19:44:23.844Z | listed |
| 610511014 | Wrathful Will | 3399998 | 42 | 0 | 3598 | 2026-12-07T19:44:23.844Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610710006 | Fine Thick Balaur Horn | ask\_drop\_watch | 15000 | 10 |
| 610620016 | Radiant Orichalcum Ore | ask\_rise\_watch | 970000 | 14 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 179000 | 31 |
| 610660035 | Radiant Diamond Gemstone | ask\_rise\_watch | 890000 | 17 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 4000 | 1 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 350000 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 850 | 2 |
| 610650012 | Asvata Log | thin\_listing\_risk | 5500 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 188888 | 3 |
| 610680050 | Ohkra | thin\_listing\_risk | 5999 | 4 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 56000 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 29998 | 1 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
