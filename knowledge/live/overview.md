---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-26T13:44:25.428Z"
x-argyros-observed-at: "2026-12-26T12:44:25.428Z"
x-argyros-expired-after: "2026-12-26T15:44:25.428Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "75027842e43b7fd2f351cc07487fe597184202a5d3dca06ed1024e598b6b20fb"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "4564511727b756307c29a8a2ea0fa676538705cc83e7f37d6ff061194552f392"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "d42f47be01238f1061ecf7f7e56ca6f14ad8e52060844c4d6f1e5b2aa1c4d798"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "84d966971418326091a65cb95e51fe3fdfad36346eea0bf8850ae5a881adca97"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-26T13:02:28.096819809Z | 2026-12-26T14:02:28.096819809Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-26T12:44:25.428Z. Fetched UTC: 2026-12-26T13:02:29.062246985Z. Reference-only from 2026-12-26T13:44:25.428Z; no immediate purchase advice from 2026-12-26T15:44:25.428Z. Evaluate against the reader's current clock.

Rows: 93; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1079999 | 24 | unknown | unknown | 2026-12-26T12:44:25.428Z | listed |
| 610511015 | Wrathful Ego | 2850000 | 51 | unknown | unknown | 2026-12-26T12:44:25.428Z | listed |
| 610511013 | Wrathful Mind | 2000000 | 62 | unknown | unknown | 2026-12-26T12:44:25.428Z | listed |
| 610511014 | Wrathful Will | 2600000 | 37 | unknown | unknown | 2026-12-26T12:44:25.428Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 599997 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1295 | 2 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 210000 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 150000 | 2 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 4300 | 2 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 7000 | 2 |
| 610680051 | Raydam | thin\_listing\_risk | 2900 | 1 |
| 610680053 | Conide | thin\_listing\_risk | 5000 | 4 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 134998 | 1 |
| 610720011 | Strong Leather | thin\_listing\_risk | 29999 | 2 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 13000 | 3 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
