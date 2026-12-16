---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T03:44:23.549Z"
x-argyros-observed-at: "2026-12-16T02:44:23.549Z"
x-argyros-expired-after: "2026-12-16T05:44:23.549Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "9d462c9665f68176724e305abc9b3778772c295cac744e41617fd596346d7254"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "3fe5acf65b72e2434d11c3564c2c0f3bc311bd02bc5bfa4a961bd3a362723cd6"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c4ed3de7c5f2bc82d8f23acc07ae8b415d3380ef00f9269acbc15a2da71a2533"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "d512c5addd8dd12a235898c495bf1968ef5021a56df9c140836b7858feb6a1a8"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T03:09:43.98364009Z | 2026-12-16T04:09:43.98364009Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T02:44:23.549Z. Fetched UTC: 2026-12-16T03:09:44.658959229Z. Reference-only from 2026-12-16T03:44:23.549Z; no immediate purchase advice from 2026-12-16T05:44:23.549Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 970000 | 40 | 0 | 3598 | 2026-12-16T02:44:23.549Z | listed |
| 610511015 | Wrathful Ego | 4300000 | 40 | -2.272727272727273 | 3598 | 2026-12-16T02:44:23.549Z | listed |
| 610511013 | Wrathful Mind | 3939971 | 17 | 0.5351366509662289 | 3598 | 2026-12-16T02:44:23.549Z | listed |
| 610511014 | Wrathful Will | 3100000 | 57 | 0 | 3598 | 2026-12-16T02:44:23.549Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660030 | Fine Ruby Gemstone | ask\_drop\_watch | 5000 | 19 |
| 610680050 | Ohkra | thin\_listing\_risk | 5299 | 4 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 4999 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999999 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 4666 | 1 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 34500 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 58000 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 1 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 3999 | 4 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 3500 | 2 |
| 610740010 | Ruby Powder | thin\_listing\_risk | 2480 | 3 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
