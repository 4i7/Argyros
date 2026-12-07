---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-07T03:44:23.824Z"
x-argyros-observed-at: "2026-12-07T02:44:23.824Z"
x-argyros-expired-after: "2026-12-07T05:44:23.824Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "10158024d67fa051c3718fe46b105cea98c91170f82c9a1a9df4a85a93601d01"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "f6c9d32f6928dd4d5e3d178b838d842cdc1ce1c34f3865b408606b4a5509236c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1a1b2c4184c2762cee9b8164bc9ec6620b1b77fcb4d3b28a006e0a3cf775ca53"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "1e6ddbb0e59abdfa7d4726c07e1cb3492f019ca5cc3d0629d5540f2a443fed30"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-07T02:53:24.536955771Z | 2026-12-07T03:53:24.536955771Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-07T02:44:23.824Z. Fetched UTC: 2026-12-07T02:53:25.656158956Z. Reference-only from 2026-12-07T03:44:23.824Z; no immediate purchase advice from 2026-12-07T05:44:23.824Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 919997 | 69 | unknown | unknown | 2026-12-07T02:44:23.824Z | listed |
| 610511015 | Wrathful Ego | 4800000 | 5 | unknown | unknown | 2026-12-07T02:44:23.824Z | listed |
| 610511013 | Wrathful Mind | 4555555 | 11 | unknown | unknown | 2026-12-07T02:44:23.824Z | listed |
| 610511014 | Wrathful Will | 3399999 | 60 | unknown | unknown | 2026-12-07T02:44:23.824Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 298000 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 599 | 4 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 355555 | 3 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 15999 | 3 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680051 | Raydam | thin\_listing\_risk | 3890 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 98000 | 4 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 29998 | 1 |
| 610720011 | Strong Leather | thin\_listing\_risk | 19500 | 4 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 44000 | 3 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 48900 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 51998 | 4 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
