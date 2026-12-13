---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-13T05:44:24.491Z"
x-argyros-observed-at: "2026-12-13T04:44:24.491Z"
x-argyros-expired-after: "2026-12-13T07:44:24.491Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "d56bb9b7aea7af4e877fb965177d78eccc77deb6f8fc41e98aa846d43a8dca57"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "defbe8920ab2dfe1b9f6246c86ab2fe6e0d21aeb1d062a5fddf4557829a918b7"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "8fba4c9cd8ca853a686c115f23cdb60af8d7667e22c665197dd56607a5da624b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "1b969f2048519f7114b6127674e1e07e0e59eaf088f01b815ad68865abbfca26"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-13T05:02:38.667114434Z | 2026-12-13T06:02:38.667114434Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-13T04:44:24.491Z. Fetched UTC: 2026-12-13T05:02:39.683151191Z. Reference-only from 2026-12-13T05:44:24.491Z; no immediate purchase advice from 2026-12-13T07:44:24.491Z. Evaluate against the reader's current clock.

Rows: 87; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 34 | 2.2222222222222223 | 3600 | 2026-12-13T04:44:24.491Z | listed |
| 610511015 | Wrathful Ego | 4749987 | 80 | -0.00006315802770111094 | 3600 | 2026-12-13T04:44:24.491Z | listed |
| 610511013 | Wrathful Mind | 3900000 | 80 | -2.5 | 3600 | 2026-12-13T04:44:24.491Z | listed |
| 610511014 | Wrathful Will | 3250000 | 47 | 0.0000307692402366893 | 3600 | 2026-12-13T04:44:24.491Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 44443 | 12 |
| 602460006 | Sealed Dark Veil Wings | ask\_drop\_watch | 300000 | 13 |
| 610530014 | Spiritstone | ask\_drop\_watch | 800 | 11 |
| 600590001 | Balaur's Essence | ask\_drop\_watch | 20000 | 17 |
| 610620013 | Orichalcum Ore | ask\_rise\_watch | 2500 | 8 |
| 602460003 | Sealed Ancient Aullaeu Wings | ask\_drop\_watch | 300000 | 34 |
| 602460001 | Sealed Black Fragment Wings | ask\_drop\_watch | 400000 | 22 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 4600 | 4 |
| 610670043 | Azpha | thin\_listing\_risk | 6150 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
