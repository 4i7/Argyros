---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T01:44:25.687Z"
x-argyros-observed-at: "2026-12-20T00:44:25.687Z"
x-argyros-expired-after: "2026-12-20T03:44:25.687Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "8aa04f0f1a12daefbddce984b26a887257fd9542394de3ec496f305837dd6e6f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "26263e51f9e61b5ed68cd741d2b6a726abe6a50f5f45b19d7561ade9dcfe9ddb"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "10f686e5a00614fc3d1366654b7d78a6d2c0656d362811989ac83f6b007be903"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "9390f1a6214eb535645030b88dea25703d1b539a9eaf85762d20d479d22a06fa"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T01:02:18.304029932Z | 2026-12-20T02:02:18.304029932Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T00:44:25.687Z. Fetched UTC: 2026-12-20T01:02:19.99138353Z. Reference-only from 2026-12-20T01:44:25.687Z; no immediate purchase advice from 2026-12-20T03:44:25.687Z. Evaluate against the reader's current clock.

Rows: 92; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1000000 | 33 | unknown | unknown | 2026-12-20T00:44:25.687Z | listed |
| 610511015 | Wrathful Ego | 3844444 | 56 | unknown | unknown | 2026-12-20T00:44:25.687Z | listed |
| 610511013 | Wrathful Mind | 2900000 | 42 | unknown | unknown | 2026-12-20T00:44:25.687Z | listed |
| 610511014 | Wrathful Will | 3488888 | 14 | unknown | unknown | 2026-12-20T00:44:25.687Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1290000 | 1 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 848000 | 4 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2798 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 11999 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 3500 | 4 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 235000 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 233333 | 1 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 5999 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 2800 | 1 |
| 610680050 | Ohkra | thin\_listing\_risk | 3780 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 5900 | 2 |

Showing up to 12 of 24 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
