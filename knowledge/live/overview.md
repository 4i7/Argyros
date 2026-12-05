---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-05T08:10:52.51Z"
x-argyros-observed-at: "2026-12-05T07:10:52.51Z"
x-argyros-expired-after: "2026-12-05T10:10:52.51Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "1c15f4002b50b4e484d49d31982499de93bf1f6a7f973c492c75bfd1038b1bda"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "cc154f472b39c133e6a392455d9ce62fb5c8ce63c79a744bacdf825d7448d33d"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "ee5b0653ab15a0dfc72b54aaea091c74076e76e25e7302b999dc9b4eb959e9bd"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "3f3067704dfa0827adb64303e1e059e40e3d3e9f932a77a18699d780097aaeb6"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-05T07:52:39.536358174Z | 2026-12-05T08:52:39.536358174Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T07:10:52.51Z. Fetched UTC: 2026-12-05T07:52:41.152391824Z. Reference-only from 2026-12-05T08:10:52.51Z; no immediate purchase advice from 2026-12-05T10:10:52.51Z. Evaluate against the reader's current clock.

Rows: 87; listed: 72; listed at this observation: 72; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 949999 | 25 | 0 | 3600 | 2026-12-05T07:10:52.51Z | listed |
| 610511015 | Wrathful Ego | 4749999 | 14 | 0 | 3600 | 2026-12-05T07:10:52.51Z | listed |
| 610511013 | Wrathful Mind | 4222200 | 57 | -0.00047368445983392624 | 3600 | 2026-12-05T07:10:52.51Z | listed |
| 610511014 | Wrathful Will | 3500000 | 69 | -1.4084229319501216 | 3600 | 2026-12-05T07:10:52.51Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610512002 | Soft Balaur Meat | ask\_rise\_watch | 5500 | 21 |
| 610660032 | Pure Diamond Gemstone | ask\_drop\_watch | 170000 | 21 |
| 610660034 | Radiant Sapphire Gemstone | ask\_drop\_watch | 955555 | 8 |
| 610620014 | Fine Orichalcum Ore | ask\_rise\_watch | 5499 | 5 |
| 610660026 | Diamond Gemstone | ask\_drop\_watch | 5000 | 14 |
| 610660028 | Fine Sapphire Gemstone | thin\_listing\_risk | 9996 | 3 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 1500 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 5000 | 2 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 3500 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 6980 | 1 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 999999 | 3 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 970000 | 2 |

Showing up to 12 of 30 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
