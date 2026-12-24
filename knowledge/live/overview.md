---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-24T09:44:26.503Z"
x-argyros-observed-at: "2026-12-24T08:44:26.503Z"
x-argyros-expired-after: "2026-12-24T11:44:26.503Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "760b1b56c92d80f5a5c6c8439d3b60113e112d5569580567c565a21305313aa2"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "aee4ec1300588abc48837f0dc6312b2d52345eb73b41b64a002e70ea537a4621"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "d5bc2214293f3e3ff602140658834d9b999d21a5a261fbd4c55b7bf90f64663b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "4347ba8325b49ec8a7f737b2fee0f59967877f4dcda219fa0f6ca6e14a96d9dc"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-24T09:18:34.393241467Z | 2026-12-24T10:18:34.393241467Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-24T08:44:26.503Z. Fetched UTC: 2026-12-24T09:18:36.924341611Z. Reference-only from 2026-12-24T09:44:26.503Z; no immediate purchase advice from 2026-12-24T11:44:26.503Z. Evaluate against the reader's current clock.

Rows: 93; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 919997 | 19 | 4.664169128747587 | 3599 | 2026-12-24T08:44:26.503Z | listed |
| 610511015 | Wrathful Ego | 2900000 | 42 | -2.684563758389262 | 3599 | 2026-12-24T08:44:26.503Z | listed |
| 610511013 | Wrathful Mind | 2288888 | 66 | 4.040363636363637 | 3599 | 2026-12-24T08:44:26.503Z | listed |
| 610511014 | Wrathful Will | 2899999 | 28 | 0.0000344827824019189 | 3599 | 2026-12-24T08:44:26.503Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660031 | Pure Sapphire Gemstone | ask\_rise\_watch | 234997 | 15 |
| 600590001 | Balaur's Essence | ask\_rise\_watch | 61000 | 14 |
| 602460005 | Sealed Kromede Wings | ask\_drop\_watch | 500000 | 17 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 98000000 | 2 |
| 610530011 | Raw Leather | thin\_listing\_risk | 9000 | 1 |
| 610512002 | Soft Balaur Meat | thin\_listing\_risk | 28499 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1222 | 2 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 9000 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 180000 | 3 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15990 | 1 |

Showing up to 12 of 26 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
