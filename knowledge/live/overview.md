---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-30T15:44:25.108Z"
x-argyros-observed-at: "2026-12-30T14:44:25.108Z"
x-argyros-expired-after: "2026-12-30T17:44:25.108Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "344ee1482b27a5fc46789cd9890af3aa5003466ca09c736962bd55d468dce89b"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "1d80682dd61447ccb7090169916e82dc2b46f4ff37646d1257cda765ea3e88d5"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "42a0effeb02bb845d1a5f5818cb855ed40bf778175d6aa8daa01e8a6d5de98db"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "64fa0d7e881e2461ec06c9d4a1e273ab078b89aefbcac4bf21b0c0e2200f5d58"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-30T15:22:07.563768641Z | 2026-12-30T16:22:07.563768641Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-30T14:44:25.108Z. Fetched UTC: 2026-12-30T15:22:08.679208922Z. Reference-only from 2026-12-30T15:44:25.108Z; no immediate purchase advice from 2026-12-30T17:44:25.108Z. Evaluate against the reader's current clock.

Rows: 93; listed: 72; listed at this observation: 72; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 999999 | 46 | unknown | unknown | 2026-12-30T14:44:25.108Z | listed |
| 610511015 | Wrathful Ego | 3300000 | 22 | unknown | unknown | 2026-12-30T14:44:25.108Z | listed |
| 610511013 | Wrathful Mind | 2696666 | 9 | unknown | unknown | 2026-12-30T14:44:25.108Z | listed |
| 610511014 | Wrathful Will | 2750530 | 2 | unknown | unknown | 2026-12-30T14:44:25.108Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 595000 | 4 |
| 610511014 | Wrathful Will | thin\_listing\_risk | 2750530 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 65000000 | 3 |
| 610512002 | Soft Balaur Meat | thin\_listing\_risk | 39933 | 1 |
| 610530001 | Refining Stone | thin\_listing\_risk | 1199 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 7999 | 3 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 159998 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 4200 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 14800 | 4 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 12000 | 1 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
