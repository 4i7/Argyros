---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-05T21:44:25.701Z"
x-argyros-observed-at: "2026-12-05T20:44:25.701Z"
x-argyros-expired-after: "2026-12-05T23:44:25.701Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "34ad48e5bbeedd82949963a5855709019a6d3c10913bc8824ddd50097f066816"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "7f9dec7046966895f0e511edac7b6c20d8953c2fad9fafdb2faac47ec68a2bb0"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c85b09863cec6099ddb0e9074d40ba4ba6c504545518de22889e25e6b3ea39b5"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "219e028aa5222e9b72c99454bae0aaddda8c3821e7a6578c0c3478227de4eb60"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-05T20:48:01.425933899Z | 2026-12-05T21:48:01.425933899Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T20:44:25.701Z. Fetched UTC: 2026-12-05T20:48:02.432235146Z. Reference-only from 2026-12-05T21:44:25.701Z; no immediate purchase advice from 2026-12-05T23:44:25.701Z. Evaluate against the reader's current clock.

Rows: 87; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 890000 | 32 | unknown | unknown | 2026-12-05T20:44:25.701Z | listed |
| 610511015 | Wrathful Ego | 4699900 | 24 | unknown | unknown | 2026-12-05T20:44:25.701Z | listed |
| 610511013 | Wrathful Mind | 4444443 | 15 | unknown | unknown | 2026-12-05T20:44:25.701Z | listed |
| 610511014 | Wrathful Will | 3599999 | 56 | unknown | unknown | 2026-12-05T20:44:25.701Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 13900 | 3 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680049 | Morfa | thin\_listing\_risk | 3500 | 1 |
| 610680053 | Conide | thin\_listing\_risk | 5500 | 3 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33333 | 3 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9900 | 2 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 13500 | 1 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 49997 | 1 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 49997 | 1 |
| 610740015 | Magic Crystal | thin\_listing\_risk | 900 | 2 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
