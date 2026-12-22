---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-22T20:44:23.922Z"
x-argyros-observed-at: "2026-12-22T19:44:23.922Z"
x-argyros-expired-after: "2026-12-22T22:44:23.922Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "978dbacd65cb9e75738e9f0512f71d435c589c9c9cbc7f0c952e6b9333aaffa2"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "0ec9db547a8a9dd6e9e9bcf714024d8790de58ed389faca31d18a84bc7a2e87c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "21ffbf23c8c192170a8e0ecab8a40777d93563d1407c3e41f551ab1d66465f9e"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "93bbb181f51a7121c55071d94d7693879fc96684243a53079f18f0e44e8dc7cd"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-22T20:02:25.463722861Z | 2026-12-22T21:02:25.463722861Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-22T19:44:23.922Z. Fetched UTC: 2026-12-22T20:02:26.883384807Z. Reference-only from 2026-12-22T20:44:23.922Z; no immediate purchase advice from 2026-12-22T22:44:23.922Z. Evaluate against the reader's current clock.

Rows: 93; listed: 76; listed at this observation: 76; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 855555 | 55 | unknown | unknown | 2026-12-22T19:44:23.922Z | listed |
| 610511015 | Wrathful Ego | 3298999 | 51 | unknown | unknown | 2026-12-22T19:44:23.922Z | listed |
| 610511013 | Wrathful Mind | 2800000 | 30 | unknown | unknown | 2026-12-22T19:44:23.922Z | listed |
| 610511014 | Wrathful Will | 2999999 | 52 | unknown | unknown | 2026-12-22T19:44:23.922Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 71500000 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 2 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15999 | 2 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 100000 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 100000 | 4 |
| 610710013 | Tanned Robust Balaur Leather | thin\_listing\_risk | 110000 | 1 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
