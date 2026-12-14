---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-14T02:44:24.622Z"
x-argyros-observed-at: "2026-12-14T01:44:24.622Z"
x-argyros-expired-after: "2026-12-14T04:44:24.622Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "64c1d26564614ce0c0c95e0e5901c3fa0e87765ce9c7164904cab19cb8d69d1d"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "7a276793ce5719fbe70be18e421cfdd7626ec18a72b7a6ff8bd9e33d4de23d39"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "dc2e5ba87d10d179ea8a2d73f014513017b27069a3cf442fd376b90d5f86a3c7"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "8627d025f23b50b1cbae440d38b8b132bb24325389b92e30f75d494544a34bcf"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-14T02:02:16.439606433Z | 2026-12-14T03:02:16.439606433Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-14T01:44:24.622Z. Fetched UTC: 2026-12-14T02:02:17.566724312Z. Reference-only from 2026-12-14T02:44:24.622Z; no immediate purchase advice from 2026-12-14T04:44:24.622Z. Evaluate against the reader's current clock.

Rows: 87; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 990000 | 29 | unknown | unknown | 2026-12-14T01:44:24.622Z | listed |
| 610511015 | Wrathful Ego | 4480000 | 58 | unknown | unknown | 2026-12-14T01:44:24.622Z | listed |
| 610511013 | Wrathful Mind | 3939980 | 69 | unknown | unknown | 2026-12-14T01:44:24.622Z | listed |
| 610511014 | Wrathful Will | 3199990 | 59 | unknown | unknown | 2026-12-14T01:44:24.622Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 144444 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4444 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 2 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 55000 | 2 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9997 | 3 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 60000 | 3 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 4 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 555 | 1 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
