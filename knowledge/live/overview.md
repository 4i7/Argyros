---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T20:44:24.256Z"
x-argyros-observed-at: "2026-12-16T19:44:24.256Z"
x-argyros-expired-after: "2026-12-16T22:44:24.256Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "868b27c8b5b61411328b93173ea8a6f8593b4dd67c10189ce9a965a384f369b1"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "f13d0fb8e2f014a1bb1cc500df900bc208a2c8f3bf12beb0aedfdf8f6dd65d84"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "0f8ca3312aa51365acb2cb3a9d01e6dd3a7332cae132d3ca8187a066fb8f3b38"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "77ffeba6fb763c0dd446e37a6cc5f43902bd25f97dea43746937fae4d71e4c17"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T20:02:30.784525649Z | 2026-12-16T21:02:30.784525649Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T19:44:24.256Z. Fetched UTC: 2026-12-16T20:02:32.423086007Z. Reference-only from 2026-12-16T20:44:24.256Z; no immediate purchase advice from 2026-12-16T22:44:24.256Z. Evaluate against the reader's current clock.

Rows: 91; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 93; accepted: 91; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 890000 | 34 | -7.291666666666667 | 3599 | 2026-12-16T19:44:24.256Z | listed |
| 610511015 | Wrathful Ego | 4100000 | 7 | -6.605603436002629 | 3599 | 2026-12-16T19:44:24.256Z | listed |
| 610511013 | Wrathful Mind | 3500000 | 31 | -2.7777507715974368 | 3599 | 2026-12-16T19:44:24.256Z | listed |
| 610511014 | Wrathful Will | 3158999 | 2 | 5.299966666666666 | 3599 | 2026-12-16T19:44:24.256Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531001 | Fresh Raw Meat | ask\_drop\_watch | 1200 | 18 |
| 610530001 | Refining Stone | ask\_drop\_watch | 470 | 40 |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 285000 | 22 |
| 610650012 | Asvata Log | ask\_drop\_watch | 7000 | 11 |
| 516520001 | Amplify Stone (Heroic) | ask\_drop\_watch | 480000 | 8 |
| 610660030 | Fine Ruby Gemstone | ask\_rise\_watch | 6600 | 5 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 319000 | 4 |
| 610511014 | Wrathful Will | thin\_listing\_risk | 3158999 | 2 |
| 610680050 | Ohkra | thin\_listing\_risk | 5299 | 3 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 1000000 | 3 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1299999 | 4 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 1400000 | 1 |

Showing up to 12 of 28 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
