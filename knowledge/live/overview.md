---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-25T16:44:25.352Z"
x-argyros-observed-at: "2026-12-25T15:44:25.352Z"
x-argyros-expired-after: "2026-12-25T18:44:25.352Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "641ac3953716e9ee819506adb16b106cb078d397f49ae95bafba57ce75abc8da"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "79f7fb27e2847461d989c0a7dee331073411deacf50f455ef83082286b713760"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "725b82fd3f4e90a926eff5d7c6ea032853d73c83f066fcdea84a82ca35b1c738"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "bf34c75d16466d7af7a9b5888254ab0375464a749759828362daac4d7b7c9b60"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-25T15:51:23.944994095Z | 2026-12-25T16:51:23.944994095Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-25T15:44:25.352Z. Fetched UTC: 2026-12-25T15:51:25.531498807Z. Reference-only from 2026-12-25T16:44:25.352Z; no immediate purchase advice from 2026-12-25T18:44:25.352Z. Evaluate against the reader's current clock.

Rows: 93; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 39 | unknown | unknown | 2026-12-25T15:44:25.352Z | listed |
| 610511015 | Wrathful Ego | 2600000 | 76 | unknown | unknown | 2026-12-25T15:44:25.352Z | listed |
| 610511013 | Wrathful Mind | 2000000 | 46 | unknown | unknown | 2026-12-25T15:44:25.352Z | listed |
| 610511014 | Wrathful Will | 2400000 | 38 | unknown | unknown | 2026-12-25T15:44:25.352Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 622222 | 4 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 89000000 | 3 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 650000 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1295 | 3 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 120000 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 159980 | 4 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 14000 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 8000 | 3 |
| 610680050 | Ohkra | thin\_listing\_risk | 5149 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 3000 | 3 |
| 610680053 | Conide | thin\_listing\_risk | 3768 | 1 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
