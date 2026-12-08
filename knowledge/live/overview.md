---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-08T13:44:26.202Z"
x-argyros-observed-at: "2026-12-08T12:44:26.202Z"
x-argyros-expired-after: "2026-12-08T15:44:26.202Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c3fedd799bf7345fbe5cb97e7fec83fdb40e1e8ff8901b2b1166ec33b6d0e470"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "4382b75a2c8818003c298b5a1b06fba5a1e4de636b0ec026bed50022c3a700c1"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "cbeec3b89630ffc5aa6965751f7f9049410ad6dc517672031872c739acdc64a0"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "b988884a70543ee42512bbf5daf48c5218967c6aaf178ea39450b0873c4bcb46"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-08T13:29:00.563980913Z | 2026-12-08T14:29:00.563980913Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-08T12:44:26.202Z. Fetched UTC: 2026-12-08T13:29:01.574490214Z. Reference-only from 2026-12-08T13:44:26.202Z; no immediate purchase advice from 2026-12-08T15:44:26.202Z. Evaluate against the reader's current clock.

Rows: 87; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 880000 | 79 | unknown | unknown | 2026-12-08T12:44:26.202Z | listed |
| 610511015 | Wrathful Ego | 4999999 | 40 | unknown | unknown | 2026-12-08T12:44:26.202Z | listed |
| 610511013 | Wrathful Mind | 4435000 | 24 | unknown | unknown | 2026-12-08T12:44:26.202Z | listed |
| 610511014 | Wrathful Will | 3199999 | 60 | unknown | unknown | 2026-12-08T12:44:26.202Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 540000 | 1 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 300000 | 1 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 288888 | 4 |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 349800 | 3 |
| 610530001 | Refining Stone | thin\_listing\_risk | 344 | 4 |
| 610530014 | Spiritstone | thin\_listing\_risk | 688 | 4 |
| 610680050 | Ohkra | thin\_listing\_risk | 5000 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 3889 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33333 | 4 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 60000 | 3 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 56000 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 29998 | 1 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
