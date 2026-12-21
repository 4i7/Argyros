---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-21T00:44:25.414Z"
x-argyros-observed-at: "2026-12-20T23:44:25.414Z"
x-argyros-expired-after: "2026-12-21T02:44:25.414Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "9ab3229bc14590d595e76d0faa8bfa1df8fb4de9590ee340c5a93f154ca0706f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "fe06ea6b3dc894e4b6dc6d85385c57c1c3285904a38877d2ff3839a9e1e67e5c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "3d3bfef510baf9d2da536df0cfc832216919692e3d630ac2766e36c1d1ad80c1"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "9e930d9c633423d44254c8eeac78d38b9013777b3bcd871993123fdf1b221c77"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-21T00:02:43.756822725Z | 2026-12-21T01:02:43.756822725Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T23:44:25.414Z. Fetched UTC: 2026-12-21T00:02:44.981102942Z. Reference-only from 2026-12-21T00:44:25.414Z; no immediate purchase advice from 2026-12-21T02:44:25.414Z. Evaluate against the reader's current clock.

Rows: 92; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 945000 | 68 | -0.5158437730287398 | 3600 | 2026-12-20T23:44:25.414Z | listed |
| 610511015 | Wrathful Ego | 3333333 | 44 | -1.960794117647059 | 3600 | 2026-12-20T23:44:25.414Z | listed |
| 610511013 | Wrathful Mind | 2900000 | 30 | 0 | 3600 | 2026-12-20T23:44:25.414Z | listed |
| 610511014 | Wrathful Will | 3149966 | 29 | 0 | 3600 | 2026-12-20T23:44:25.414Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 190000 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 28000 | 2 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 15500 | 2 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 9000 | 4 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 22222 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 17000 | 1 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 110000 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 500 | 2 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 2500 | 1 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
