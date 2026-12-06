---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-06T21:44:24.16Z"
x-argyros-observed-at: "2026-12-06T20:44:24.16Z"
x-argyros-expired-after: "2026-12-06T23:44:24.16Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e2f25da700c2a203343a698d1213a70e15d47ed79e28b430f8f4643950b6eb65"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "52ea52c4fca8b3f870f271c23ce98529ed6a5bbabbdc427e9319336c4cbb70b5"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "8d9875f6f951ef0783159f4c477b5557cfb7ebae34db028874e380cdaea61fce"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "c65f98aa009a06fe6d136ab553e0eef47ffc39156a7fef67f85ae8d27f358e6b"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-06T21:33:01.360437016Z | 2026-12-06T22:33:01.360437016Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-06T20:44:24.16Z. Fetched UTC: 2026-12-06T21:33:02.030745174Z. Reference-only from 2026-12-06T21:44:24.16Z; no immediate purchase advice from 2026-12-06T23:44:24.16Z. Evaluate against the reader's current clock.

Rows: 87; listed: 72; listed at this observation: 72; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 64 | 0.546448087431694 | 3599 | 2026-12-06T20:44:24.16Z | listed |
| 610511015 | Wrathful Ego | 4979998 | 13 | 0 | 3599 | 2026-12-06T20:44:24.16Z | listed |
| 610511013 | Wrathful Mind | 4500000 | 39 | 0.000022222227160494925 | 3599 | 2026-12-06T20:44:24.16Z | listed |
| 610511014 | Wrathful Will | 3399999 | 53 | 4.615353846153846 | 3599 | 2026-12-06T20:44:24.16Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 34000 | 18 |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 179999 | 5 |
| 610530011 | Raw Leather | ask\_rise\_watch | 9000 | 28 |
| 610660031 | Pure Sapphire Gemstone | ask\_drop\_watch | 200000 | 19 |
| 610660030 | Fine Ruby Gemstone | ask\_rise\_watch | 9500 | 19 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 300000 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 355555 | 3 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 25000 | 1 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680051 | Raydam | thin\_listing\_risk | 3900 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 98000 | 4 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
