---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-31T09:44:24.529Z"
x-argyros-observed-at: "2026-12-31T08:44:24.529Z"
x-argyros-expired-after: "2026-12-31T11:44:24.529Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e0b38856c6779ab80dacd924d6157206cf366d5046890c3601be80d75fe9a2ac"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "13d5f69d84484ba03f21708aede8c888c26f1b79e8cd4ef03b251d2c1bb4d88b"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "8d2bc3629e8eda08fcc66e2db0f97ee6071af51d2dbf5df85882b0afcbae915b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "8e4a2d0a2b380fc0a8802c693dbdf14cb779bd132990483d82561d0f38f4362c"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-31T08:50:10.772341158Z | 2026-12-31T09:50:10.772341158Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-31T08:44:24.529Z. Fetched UTC: 2026-12-31T08:50:11.731650017Z. Reference-only from 2026-12-31T09:44:24.529Z; no immediate purchase advice from 2026-12-31T11:44:24.529Z. Evaluate against the reader's current clock.

Rows: 93; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899997 | 38 | -0.0003333333333333333 | 3598 | 2026-12-31T08:44:24.529Z | listed |
| 610511015 | Wrathful Ego | 3100000 | 17 | 3.3333333333333335 | 3598 | 2026-12-31T08:44:24.529Z | listed |
| 610511013 | Wrathful Mind | 2050000 | 34 | -6.818181818181818 | 3598 | 2026-12-31T08:44:24.529Z | listed |
| 610511014 | Wrathful Will | 3000000 | 37 | 0 | 3598 | 2026-12-31T08:44:24.529Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 650000 | 21 |
| 610660034 | Radiant Sapphire Gemstone | ask\_rise\_watch | 1100000 | 12 |
| 610740001 | Spiritstone Powder | ask\_drop\_watch | 750 | 14 |
| 610620013 | Orichalcum Ore | ask\_rise\_watch | 3499 | 14 |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 450000 | 29 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 139999 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 8400 | 1 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 500000 | 4 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 60000000 | 4 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 1199 | 2 |
| 610660028 | Fine Sapphire Gemstone | thin\_listing\_risk | 7800 | 4 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 10000 | 2 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
