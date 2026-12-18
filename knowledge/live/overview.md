---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T02:44:25.553Z"
x-argyros-observed-at: "2026-12-18T01:44:25.553Z"
x-argyros-expired-after: "2026-12-18T04:44:25.553Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "be53d28af245457b906e34520b180aba4cf27d51a5f927538637d7e6bd4a93cc"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "99d12e00f9c2fe315ee27d99e0edf0bbab0e2a89d6dac921f48de0e5b6f14d32"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "2130c1ed628c20ea474bc958ef16511710444f44dd8fc348c0ade0d77a1b0d2a"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "8adfd1822548f3944d9d6d3b1628bb856bc62961112443ae37b727dcf907843e"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T02:16:22.657004432Z | 2026-12-18T03:16:22.657004432Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T01:44:25.553Z. Fetched UTC: 2026-12-18T02:16:23.446862229Z. Reference-only from 2026-12-18T02:44:25.553Z; no immediate purchase advice from 2026-12-18T04:44:25.553Z. Evaluate against the reader's current clock.

Rows: 92; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 980000 | 29 | 2.0838650201303133 | 3600 | 2026-12-18T01:44:25.553Z | listed |
| 610511015 | Wrathful Ego | 4111111 | 25 | 0 | 3600 | 2026-12-18T01:44:25.553Z | listed |
| 610511013 | Wrathful Mind | 3409990 | 47 | 0 | 3600 | 2026-12-18T01:44:25.553Z | listed |
| 610511014 | Wrathful Will | 3666666 | 38 | -2.22224 | 3600 | 2026-12-18T01:44:25.553Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | ask\_drop\_watch | 900000 | 18 |
| 610670044 | Calendula | thin\_listing\_risk | 5200 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 78000000 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 149999 | 2 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1000000 | 4 |
| 610660025 | Sapphire Gemstone | thin\_listing\_risk | 4594 | 4 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5000 | 1 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 2650 | 4 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 3800 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 4000 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 200000 | 2 |

Showing up to 12 of 24 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
