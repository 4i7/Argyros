---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-27T04:44:23.494Z"
x-argyros-observed-at: "2026-12-27T03:44:23.494Z"
x-argyros-expired-after: "2026-12-27T06:44:23.494Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "6b6a90a859a154c75f3716d0d2322da87b40967d4e0f4ad83868caa042fe55aa"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "8c1e4ca7b59848d657eeec0bde8593abc8e8a403fb7b08e22f2d89a1021ae0fe"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "a00a7300c7dd1a021f76cbd6dab05f81dcf93205ef322a4b0a2ce7bc79cd0ab2"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "094d22a719d2259b855bac89dc86f40a7d1b4f009985d40830dd54a4293043de"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-27T04:02:25.854452209Z | 2026-12-27T05:02:25.854452209Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-27T03:44:23.494Z. Fetched UTC: 2026-12-27T04:02:27.755850046Z. Reference-only from 2026-12-27T04:44:23.494Z; no immediate purchase advice from 2026-12-27T06:44:23.494Z. Evaluate against the reader's current clock.

Rows: 93; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 910000 | 38 | 0 | 3599 | 2026-12-27T03:44:23.494Z | listed |
| 610511015 | Wrathful Ego | 2849995 | 49 | 0 | 3599 | 2026-12-27T03:44:23.494Z | listed |
| 610511013 | Wrathful Mind | 2000000 | 41 | 0 | 3599 | 2026-12-27T03:44:23.494Z | listed |
| 610511014 | Wrathful Will | 2500000 | 33 | -3.8461538461538463 | 3599 | 2026-12-27T03:44:23.494Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660035 | Radiant Diamond Gemstone | ask\_drop\_watch | 1040000 | 8 |
| 610620014 | Fine Orichalcum Ore | ask\_rise\_watch | 8199 | 30 |
| 602460001 | Sealed Black Fragment Wings | ask\_drop\_watch | 500000 | 21 |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 177777 | 20 |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 62000 | 18 |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 208887 | 46 |
| 610660036 | Radiant Ruby Gemstone | ask\_drop\_watch | 1180000 | 7 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 2700 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1678 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 75000000 | 4 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 1333 | 2 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 130000 | 4 |

Showing up to 12 of 29 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
