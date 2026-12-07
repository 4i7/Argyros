---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-07T08:44:26.933Z"
x-argyros-observed-at: "2026-12-07T07:44:26.933Z"
x-argyros-expired-after: "2026-12-07T10:44:26.933Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "af78c085285bc1f81a691e62c149ea8f2ce0be05d5d00eac01bb61d4081aea81"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a53e6386e46c1fbe4def5e4b619cf4020ee6e49de47284b61aa35fa640391735"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "76e1c9482ee546188b4f996b3e3d48b291489c3120fe752bbd5746cbda051fd3"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "7c7fc43a66b5ce731aa6275347ffcd1f348ca0daecfb142cb55b9a7d8a1902a2"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-07T08:38:58.615490882Z | 2026-12-07T09:38:58.615490882Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-07T07:44:26.933Z. Fetched UTC: 2026-12-07T08:38:59.641543752Z. Reference-only from 2026-12-07T08:44:26.933Z; no immediate purchase advice from 2026-12-07T10:44:26.933Z. Evaluate against the reader's current clock.

Rows: 87; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 890000 | 68 | unknown | unknown | 2026-12-07T07:44:26.933Z | listed |
| 610511015 | Wrathful Ego | 5055554 | 20 | unknown | unknown | 2026-12-07T07:44:26.933Z | listed |
| 610511013 | Wrathful Mind | 4499000 | 14 | unknown | unknown | 2026-12-07T07:44:26.933Z | listed |
| 610511014 | Wrathful Will | 3180000 | 81 | unknown | unknown | 2026-12-07T07:44:26.933Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 355555 | 3 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 230000 | 2 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680050 | Ohkra | thin\_listing\_risk | 6000 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 3890 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 98000 | 4 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 56000 | 4 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 29998 | 1 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 48999 | 1 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 51998 | 3 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 500 | 4 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 4300 | 4 |

Showing up to 12 of 13 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
