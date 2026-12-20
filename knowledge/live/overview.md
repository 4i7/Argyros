---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T02:44:25.273Z"
x-argyros-observed-at: "2026-12-20T01:44:25.273Z"
x-argyros-expired-after: "2026-12-20T04:44:25.273Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "37ebefb3277fd4260c016eea149e02538a9cacf9cae90d6884e78b90afcf4054"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "cf02b614c3c3c57d709722368813648cfb48ec55fe6aa57c32bf1712df21546c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "6a0b35a6fa32407930835e5110587c5bacbb9ac0120e383900474bb2d422bd8e"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "ffbf49287597d9036087531b2f340c985164845463f734ea018cdbf452c51029"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T02:20:42.471271511Z | 2026-12-20T03:20:42.471271511Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T01:44:25.273Z. Fetched UTC: 2026-12-20T02:20:43.429206489Z. Reference-only from 2026-12-20T02:44:25.273Z; no immediate purchase advice from 2026-12-20T04:44:25.273Z. Evaluate against the reader's current clock.

Rows: 92; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 999999 | 37 | -0.0001 | 3600 | 2026-12-20T01:44:25.273Z | listed |
| 610511015 | Wrathful Ego | 3719997 | 52 | -3.2370610678683316 | 3600 | 2026-12-20T01:44:25.273Z | listed |
| 610511013 | Wrathful Mind | 2900000 | 38 | 0 | 3600 | 2026-12-20T01:44:25.273Z | listed |
| 610511014 | Wrathful Will | 3488888 | 7 | 0 | 3600 | 2026-12-20T01:44:25.273Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660026 | Diamond Gemstone | ask\_drop\_watch | 3000 | 6 |
| 602460003 | Sealed Ancient Aullaeu Wings | ask\_drop\_watch | 398000 | 13 |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 57885 | 24 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 1000000 | 15 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 530000 | 4 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1290000 | 1 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2798 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 11999 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 3500 | 4 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 235000 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 233333 | 1 |

Showing up to 12 of 28 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
