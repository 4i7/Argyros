---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-03T15:10:53.202Z"
x-argyros-observed-at: "2026-12-03T14:10:53.202Z"
x-argyros-expired-after: "2026-12-03T17:10:53.202Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "ad316e6cebb67a3331cdc5c2ba843962cf56a560e853f9ada87a9f6832f76f9f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "f511e2443450bb08652daab6a8fd9547f6bb2e6934ed25cd922fdc0cb488af67"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "50999f5d5dba4efc5f9b822676e7f4335811f4fa7db83750ff09006c8f435603"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "79a07703108732886b06a8cfebf49bde9eaa19259bc6b36d316953a8b4dc1d6a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-03T15:06:49.643903502Z | 2026-12-03T16:06:49.643903502Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-03T14:10:53.202Z. Fetched UTC: 2026-12-03T15:06:51.417551774Z. Reference-only from 2026-12-03T15:10:53.202Z; no immediate purchase advice from 2026-12-03T17:10:53.202Z. Evaluate against the reader's current clock.

Rows: 87; listed: 73; listed at this observation: 73; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 780000 | 69 | unknown | unknown | 2026-12-03T14:10:53.202Z | listed |
| 610511015 | Wrathful Ego | 4500000 | 59 | unknown | unknown | 2026-12-03T14:10:53.202Z | listed |
| 610511013 | Wrathful Mind | 4400000 | 56 | unknown | unknown | 2026-12-03T14:10:53.202Z | listed |
| 610511014 | Wrathful Will | 3488840 | 68 | unknown | unknown | 2026-12-03T14:10:53.202Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530010 | Artisan's Ultimate Refining Stone | thin\_listing\_risk | 4100000 | 2 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7199 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 2 |
| 610650015 | Pure Yggdrasil Log | thin\_listing\_risk | 500 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 350000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 799997 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 150000 | 3 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 1000000 | 1 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670042 | Targena | thin\_listing\_risk | 100 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 2 |

Showing up to 12 of 29 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
