---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-22T04:44:22.442Z"
x-argyros-observed-at: "2026-12-22T03:44:22.442Z"
x-argyros-expired-after: "2026-12-22T06:44:22.442Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "7f5a046bc9f0a1b62dac6b48ef26bea05456a8a31b904abf4513d058316d67c0"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "73acbe15d0cabaf1ece25ded6e31fb188d1ede19f5c1b84d76994f950210e9fe"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "aa69662853c8cef520570598c461c0ff06bf206d9aa9da9a048c9ce708fb0fa9"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "d2e062a892d5dfd75229193a87c390ced4b1ab1153304c0c3a858a86ae4b499b"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-22T04:10:07.230189899Z | 2026-12-22T05:10:07.230189899Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-22T03:44:22.442Z. Fetched UTC: 2026-12-22T04:10:08.078005906Z. Reference-only from 2026-12-22T04:44:22.442Z; no immediate purchase advice from 2026-12-22T06:44:22.442Z. Evaluate against the reader's current clock.

Rows: 92; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 857000 | 94 | 0.8235294117647058 | 3598 | 2026-12-22T03:44:22.442Z | listed |
| 610511015 | Wrathful Ego | 3288888 | 45 | 5.0324017950326185 | 3598 | 2026-12-22T03:44:22.442Z | listed |
| 610511013 | Wrathful Mind | 2722999 | 27 | 0 | 3598 | 2026-12-22T03:44:22.442Z | listed |
| 610511014 | Wrathful Will | 3300000 | 14 | 10 | 3598 | 2026-12-22T03:44:22.442Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620013 | Orichalcum Ore | ask\_rise\_watch | 4000 | 22 |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 219999 | 16 |
| 602460006 | Sealed Dark Veil Wings | ask\_rise\_watch | 777777 | 22 |
| 610660036 | Radiant Ruby Gemstone | ask\_rise\_watch | 949990 | 15 |
| 610511014 | Wrathful Will | ask\_rise\_watch | 3300000 | 14 |
| 516520001 | Amplify Stone (Heroic) | ask\_drop\_watch | 400000 | 31 |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 200000 | 60 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 190000 | 4 |
| 610530011 | Raw Leather | thin\_listing\_risk | 8881 | 4 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 16000 | 1 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 71500000 | 1 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 1993 | 3 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
