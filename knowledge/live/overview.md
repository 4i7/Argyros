---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-23T03:44:28.22Z"
x-argyros-observed-at: "2026-12-23T02:44:28.22Z"
x-argyros-expired-after: "2026-12-23T05:44:28.22Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "dd1ff595e50277dd6bd3f249bc335b07ffee461e3231339f8204707c61f5bf9a"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "97b3eeed4b711c1ab5345e8b518738c8a00c53e087d93a98f72bbd573bd19d80"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "ec31767b98178c9b91e150857a693c4c9e8999a9d34d2af9b03e4623187dbd05"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "35083f8070ec465780a0a079e430f8eaf53ad0422280da8bb022a6e3b7ae334e"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-23T03:26:52.130525161Z | 2026-12-23T04:26:52.130525161Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-23T02:44:28.22Z. Fetched UTC: 2026-12-23T03:26:53.193058366Z. Reference-only from 2026-12-23T03:44:28.22Z; no immediate purchase advice from 2026-12-23T05:44:28.22Z. Evaluate against the reader's current clock.

Rows: 93; listed: 75; listed at this observation: 75; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 840000 | 52 | unknown | unknown | 2026-12-23T02:44:28.22Z | listed |
| 610511015 | Wrathful Ego | 2998887 | 62 | unknown | unknown | 2026-12-23T02:44:28.22Z | listed |
| 610511013 | Wrathful Mind | 2840000 | 26 | unknown | unknown | 2026-12-23T02:44:28.22Z | listed |
| 610511014 | Wrathful Will | 2900000 | 58 | unknown | unknown | 2026-12-23T02:44:28.22Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 3 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15999 | 2 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 5280 | 1 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 2 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 110000 | 3 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 100000 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 100000 | 4 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
