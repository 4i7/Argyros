---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-26T01:44:26.16Z"
x-argyros-observed-at: "2026-12-26T00:44:26.16Z"
x-argyros-expired-after: "2026-12-26T03:44:26.16Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "5ddd8871a367499358e3967c6a30987d8d3f1bdcdd6dc5c4e98f47125da586e1"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "8c387b509a25718317f4b5196b32f277547dc84df96efafcc158254670810ab5"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "cd099c785cf125e90942f0f53caf8639abe2a5d25514515f25f102faad8e4d7b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "48812a349d04b89745fa8de18ee1e0d17a26366b92fc7c0e7e05d39b93218552"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-26T00:53:10.983528514Z | 2026-12-26T01:53:10.983528514Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-26T00:44:26.16Z. Fetched UTC: 2026-12-26T00:53:12.075334625Z. Reference-only from 2026-12-26T01:44:26.16Z; no immediate purchase advice from 2026-12-26T03:44:26.16Z. Evaluate against the reader's current clock.

Rows: 93; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1080000 | 27 | unknown | unknown | 2026-12-26T00:44:26.16Z | listed |
| 610511015 | Wrathful Ego | 2800000 | 49 | unknown | unknown | 2026-12-26T00:44:26.16Z | listed |
| 610511013 | Wrathful Mind | 2350000 | 37 | unknown | unknown | 2026-12-26T00:44:26.16Z | listed |
| 610511014 | Wrathful Will | 2777500 | 10 | unknown | unknown | 2026-12-26T00:44:26.16Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 89000000 | 3 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1200 | 3 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 200000 | 3 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999888 | 3 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 988888 | 3 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 3980 | 4 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 8900 | 3 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 13000 | 3 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 77777 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 3887 | 2 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 2800 | 2 |

Showing up to 12 of 13 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
