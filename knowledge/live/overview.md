---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-21T07:44:25.951Z"
x-argyros-observed-at: "2026-12-21T06:44:25.951Z"
x-argyros-expired-after: "2026-12-21T09:44:25.951Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "eaefc157961152c8b1a55ded56b008f54b83fd60d22c9de42355005c7704e616"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "95408fa98ca2f7f49a372b21d1fc9529544532914b16d620140debe0c8d71093"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "974dff6f2058899634f677fc7cc5fe18d581d70d61e11fb42dad36bd9c15abdd"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "88f5fdd3aab044add2e72f9acc767abce759657085d1030e8b5d9ef1172a91c3"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-21T07:15:24.411826652Z | 2026-12-21T08:15:24.411826652Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-21T06:44:25.951Z. Fetched UTC: 2026-12-21T07:15:25.344471301Z. Reference-only from 2026-12-21T07:44:25.951Z; no immediate purchase advice from 2026-12-21T09:44:25.951Z. Evaluate against the reader's current clock.

Rows: 92; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899999 | 78 | unknown | unknown | 2026-12-21T06:44:25.951Z | listed |
| 610511015 | Wrathful Ego | 3400000 | 52 | unknown | unknown | 2026-12-21T06:44:25.951Z | listed |
| 610511013 | Wrathful Mind | 2998994 | 27 | unknown | unknown | 2026-12-21T06:44:25.951Z | listed |
| 610511014 | Wrathful Will | 3199999 | 28 | unknown | unknown | 2026-12-21T06:44:25.951Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2498 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 190000 | 3 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 175000 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 5200 | 3 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 15500 | 2 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 5800 | 3 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 13333 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 22222 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 14980 | 3 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
