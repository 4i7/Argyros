---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-11T06:44:25.324Z"
x-argyros-observed-at: "2026-12-11T05:44:25.324Z"
x-argyros-expired-after: "2026-12-11T08:44:25.324Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "359f7f4b2e09da6a0fc9fc3dfdd59abb53dd98263cabe095c24d2779b07799e5"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "c83b671d94ba1631bea62e5fa68668de10d676dcb0cc8dc8e0b98d54b5d7055e"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "257d2cd2314a87467d95c7a0e6383e2f5a195fd2396cd9f98cbd831137e256bb"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "ae7b4f925a3ac8b35ce0deda8549be96ba2f9f3fc3c4106b6a96f8187ef8ff07"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-11T06:02:32.204392176Z | 2026-12-11T07:02:32.204392176Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-11T05:44:25.324Z. Fetched UTC: 2026-12-11T06:02:32.939017306Z. Reference-only from 2026-12-11T06:44:25.324Z; no immediate purchase advice from 2026-12-11T08:44:25.324Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 888888 | 21 | unknown | unknown | 2026-12-11T05:44:25.324Z | listed |
| 610511015 | Wrathful Ego | 5099989 | 57 | unknown | unknown | 2026-12-11T05:44:25.324Z | listed |
| 610511013 | Wrathful Mind | 4539999 | 42 | unknown | unknown | 2026-12-11T05:44:25.324Z | listed |
| 610511014 | Wrathful Will | 3799985 | 47 | unknown | unknown | 2026-12-11T05:44:25.324Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 400000 | 3 |
| 610531001 | Fresh Raw Meat | thin\_listing\_risk | 422 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 200000 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 70000 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 170000 | 2 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610680050 | Ohkra | thin\_listing\_risk | 5500 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 55000 | 3 |
| 610720011 | Strong Leather | thin\_listing\_risk | 25000 | 3 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 8000 | 1 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
