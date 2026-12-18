---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T23:44:27.056Z"
x-argyros-observed-at: "2026-12-18T22:44:27.056Z"
x-argyros-expired-after: "2026-12-19T01:44:27.056Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "eb94d40ff68e6abd699ac659de1713c8ce6f02ff69e4980f84044fdeacf32470"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "0a852b3a80322bd7733f684a3e7da22e17c585c33d72ca4f4f778a87de4a5c84"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "dcf664677eae7081cf26ccc5537065d9c2c9225ccfc8e09d982817600ad64191"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "4f2648b4ff8d16e4a79d9b617af67db734e2f45ad648b327610dbecb240cddd6"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T23:12:02.864317946Z | 2026-12-19T00:12:02.864317946Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T22:44:27.056Z. Fetched UTC: 2026-12-18T23:12:04.18847698Z. Reference-only from 2026-12-18T23:44:27.056Z; no immediate purchase advice from 2026-12-19T01:44:27.056Z. Evaluate against the reader's current clock.

Rows: 92; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 949992 | 39 | unknown | unknown | 2026-12-18T22:44:27.056Z | listed |
| 610511015 | Wrathful Ego | 3880000 | 43 | unknown | unknown | 2026-12-18T22:44:27.056Z | listed |
| 610511013 | Wrathful Mind | 3119999 | 44 | unknown | unknown | 2026-12-18T22:44:27.056Z | listed |
| 610511014 | Wrathful Will | 3444444 | 30 | unknown | unknown | 2026-12-18T22:44:27.056Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 577777 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49799998 | 2 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 450000 | 1 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 1000000 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 200000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1200000 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 10000 | 3 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 158000 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 199999 | 2 |
| 610670043 | Azpha | thin\_listing\_risk | 6700 | 3 |
| 610670044 | Calendula | thin\_listing\_risk | 4490 | 2 |

Showing up to 12 of 23 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
