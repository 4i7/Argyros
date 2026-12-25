---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-25T21:44:23.277Z"
x-argyros-observed-at: "2026-12-25T20:44:23.277Z"
x-argyros-expired-after: "2026-12-25T23:44:23.277Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e0b0f652983e79fbeb80aafa17c9ffd979d76accd6f78f9ae7b9b71a9fca1f61"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "acd4dd55b9bebf18325bbfcef47350426bac9288345e6867ea0a7c03966ed247"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "869f7b6e38c8f5d44cb7fceeba0ac9739c92f25638c7c0eaa12515fa88813086"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "7649c626f85dceedfbb0a89b2b25bbb247dd1357345a342f94506766cbdd2c0e"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-25T20:57:22.723948487Z | 2026-12-25T21:57:22.723948487Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-25T20:44:23.277Z. Fetched UTC: 2026-12-25T20:57:24.268283846Z. Reference-only from 2026-12-25T21:44:23.277Z; no immediate purchase advice from 2026-12-25T23:44:23.277Z. Evaluate against the reader's current clock.

Rows: 93; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 949998 | 35 | -2.0619608886194727 | 3598 | 2026-12-25T20:44:23.277Z | listed |
| 610511015 | Wrathful Ego | 2499999 | 78 | -7.063234200743494 | 3598 | 2026-12-25T20:44:23.277Z | listed |
| 610511013 | Wrathful Mind | 2150000 | 38 | 7.5 | 3598 | 2026-12-25T20:44:23.277Z | listed |
| 610511014 | Wrathful Will | 2500000 | 32 | -3.8461538461538463 | 3598 | 2026-12-25T20:44:23.277Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660035 | Radiant Diamond Gemstone | ask\_drop\_watch | 950000 | 6 |
| 610660029 | Fine Diamond Gemstone | ask\_drop\_watch | 7800 | 13 |
| 610660026 | Diamond Gemstone | ask\_drop\_watch | 4000 | 24 |
| 610650016 | Pure Asvata Log | ask\_drop\_watch | 170000 | 5 |
| 610660034 | Radiant Sapphire Gemstone | ask\_drop\_watch | 1200000 | 8 |
| 600590001 | Balaur's Essence | ask\_rise\_watch | 45000 | 30 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 648999 | 5 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 1498000 | 4 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 280000 | 2 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 140000 | 2 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 9500 | 1 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 500000 | 3 |

Showing up to 12 of 26 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
