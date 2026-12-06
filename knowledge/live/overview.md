---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-06T04:44:23.827Z"
x-argyros-observed-at: "2026-12-06T03:44:23.827Z"
x-argyros-expired-after: "2026-12-06T06:44:23.827Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "61ae87ad18b7799038d805c4a43290f06751e6b28b7c643a23d828f8d6f70b57"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "77649a4b2c02bf825f70aef8d7765e6d3ef9a36faabdbf1b19ed9748b1bb67ed"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "37677b012afba75f90445d5b2d8f75b90d4071a99537ff447a05050587b2689d"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "69770787decbd7c49e40c4ddad7b9c0289de668536a9cc0b631de577dec11d65"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-06T04:17:24.873310208Z | 2026-12-06T05:17:24.873310208Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-06T03:44:23.827Z. Fetched UTC: 2026-12-06T04:17:25.875872364Z. Reference-only from 2026-12-06T04:44:23.827Z; no immediate purchase advice from 2026-12-06T06:44:23.827Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899999 | 32 | unknown | unknown | 2026-12-06T03:44:23.827Z | listed |
| 610511015 | Wrathful Ego | 4899998 | 17 | unknown | unknown | 2026-12-06T03:44:23.827Z | listed |
| 610511013 | Wrathful Mind | 4550000 | 26 | unknown | unknown | 2026-12-06T03:44:23.827Z | listed |
| 610511014 | Wrathful Will | 3480000 | 47 | unknown | unknown | 2026-12-06T03:44:23.827Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610512002 | Soft Balaur Meat | thin\_listing\_risk | 3500 | 1 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 35400 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 170000 | 2 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 12800 | 4 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680054 | Pujery | thin\_listing\_risk | 5980 | 2 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 6000 | 3 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 29998 | 4 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 11000 | 4 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9500 | 4 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
