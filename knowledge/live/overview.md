---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T05:44:21.346Z"
x-argyros-observed-at: "2026-12-16T04:44:21.346Z"
x-argyros-expired-after: "2026-12-16T07:44:21.346Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "99ddb7399f57ad66dc4f5028cb39e9bfdb7957159364a2e02910f72e73ed4e8b"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "ed99b9281dead7bf900f96075741a39e259ee90eadf371b18ed3555b1c2de697"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "8b348ec5ec59beadbcd64c3cfb95bd92810ef6fd33c158dd41aad2a1c5715559"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "1e8b3d3da8f440ef3e654a09fd229c4a774aab4cb4bed4f61fb130daadfa9830"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T05:02:28.234554757Z | 2026-12-16T06:02:28.234554757Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T04:44:21.346Z. Fetched UTC: 2026-12-16T05:02:29.219861228Z. Reference-only from 2026-12-16T05:44:21.346Z; no immediate purchase advice from 2026-12-16T07:44:21.346Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 969900 | 45 | -0.010309278350515464 | 3595 | 2026-12-16T04:44:21.346Z | listed |
| 610511015 | Wrathful Ego | 4299999 | 41 | -0.00002325581395348837 | 3595 | 2026-12-16T04:44:21.346Z | listed |
| 610511013 | Wrathful Mind | 3939970 | 25 | -0.000025380897473610847 | 3595 | 2026-12-16T04:44:21.346Z | listed |
| 610511014 | Wrathful Will | 3099995 | 63 | 0 | 3595 | 2026-12-16T04:44:21.346Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660027 | Ruby Gemstone | ask\_drop\_watch | 2000 | 21 |
| 610610014 | Fine Odyle | ask\_rise\_watch | 14500 | 29 |
| 602460006 | Sealed Dark Veil Wings | ask\_drop\_watch | 350000 | 11 |
| 610650016 | Pure Asvata Log | ask\_drop\_watch | 110000 | 15 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999999 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 4666 | 1 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 34500 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 58000 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 100 | 1 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 3999 | 4 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
