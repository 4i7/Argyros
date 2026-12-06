---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-06T00:44:23.868Z"
x-argyros-observed-at: "2026-12-05T23:44:23.868Z"
x-argyros-expired-after: "2026-12-06T02:44:23.868Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "01cebbafa698f525c77453235d4e5d7a51130960daee85ef53b7ddf593b9bc38"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "3efd7dfd6b943fc67998714fb9b70e42628f3bfdd51eb7e2a06bee4335780b1e"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "96f93e7625f6369d3368444b550d003faaf7a02c40f17cac4592041f62d08868"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "78173a4660fdf047ca36087f76e2b8535def15d461cf79ef9106d8727f371524"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-06T00:44:46.209839025Z | 2026-12-06T01:44:46.209839025Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T23:44:23.868Z. Fetched UTC: 2026-12-06T00:44:48.330442164Z. Reference-only from 2026-12-06T00:44:23.868Z; no immediate purchase advice from 2026-12-06T02:44:23.868Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899998 | 34 | -0.00011111123456803841 | 3599 | 2026-12-05T23:44:23.868Z | listed |
| 610511015 | Wrathful Ego | 4760000 | 14 | 1.2787506117151428 | 3599 | 2026-12-05T23:44:23.868Z | listed |
| 610511013 | Wrathful Mind | 4444444 | 16 | -5.437361702127659 | 3599 | 2026-12-05T23:44:23.868Z | listed |
| 610511014 | Wrathful Will | 3599994 | 47 | -0.00005555561728401921 | 3599 | 2026-12-05T23:44:23.868Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660027 | Ruby Gemstone | ask\_rise\_watch | 2221 | 33 |
| 602460006 | Sealed Dark Veil Wings | ask\_rise\_watch | 280000 | 21 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 231111 | 2 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 27000 | 1 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 49800 | 4 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680053 | Conide | thin\_listing\_risk | 5888 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33333 | 4 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9900 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 49997 | 2 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
