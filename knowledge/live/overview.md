---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-17T04:44:23.456Z"
x-argyros-observed-at: "2026-12-17T03:44:23.456Z"
x-argyros-expired-after: "2026-12-17T06:44:23.456Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b3d0a08b0603a34c5c81f55085ddd325a36566083515f1efebe0a4eb25a84d15"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "96c186177d9fd5c59eaeac76567327b8e5ac0e688b88fe0408b652f1f9f7db91"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "203ee459d7597c7406429b6079fc65c39fce2aa14ad54ec0ee92f1b5f0c4daf9"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "e815b9c44a9597dd993ebbaca981bcb4565d055b560c8ac20d6820b6726b4e9a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-17T04:02:43.226784531Z | 2026-12-17T05:02:43.226784531Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-17T03:44:23.456Z. Fetched UTC: 2026-12-17T04:02:44.917376591Z. Reference-only from 2026-12-17T04:44:23.456Z; no immediate purchase advice from 2026-12-17T06:44:23.456Z. Evaluate against the reader's current clock.

Rows: 91; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 93; accepted: 91; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 45 | -0.9581225104962859 | 3600 | 2026-12-17T03:44:23.456Z | listed |
| 610511015 | Wrathful Ego | 4390000 | 9 | -6.3965884861407245 | 3600 | 2026-12-17T03:44:23.456Z | listed |
| 610511013 | Wrathful Mind | 3666000 | 18 | -5.758354755784062 | 3600 | 2026-12-17T03:44:23.456Z | listed |
| 610511014 | Wrathful Will | unknown | unknown | unknown | unknown | 2026-12-17T02:44:23.532Z | not_listed; not current |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530014 | Spiritstone | ask\_rise\_watch | 2788 | 14 |
| 600590001 | Balaur's Essence | ask\_drop\_watch | 49900 | 33 |
| 610660027 | Ruby Gemstone | ask\_rise\_watch | 2400 | 20 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 220000 | 1 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 430000 | 2 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 158999 | 3 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 599999 | 2 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 1350000 | 3 |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 580000 | 4 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 5898 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 7800 | 1 |

Showing up to 12 of 23 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
