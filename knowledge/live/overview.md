---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-15T18:44:25.718Z"
x-argyros-observed-at: "2026-12-15T17:44:25.718Z"
x-argyros-expired-after: "2026-12-15T20:44:25.718Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c03531c1703238caaf313c0aef891feffb9bd38b6e71654aedcafb4a15658439"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "e151fdc141b044a05d0473616b4f3836e9af6f41d6efee3ba4875b67d4131b65"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c40824682452764c40cdb6a10d38941386dca7af232c7e786f1dfb661520b0c4"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "c452bc2486a41ceda2b1e8dd75f4a19803049449d3af0ca94d8beb351f5c4f74"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-15T18:02:31.855130817Z | 2026-12-15T19:02:31.855130817Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-15T17:44:25.718Z. Fetched UTC: 2026-12-15T18:02:33.526812958Z. Reference-only from 2026-12-15T18:44:25.718Z; no immediate purchase advice from 2026-12-15T20:44:25.718Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 919900 | 51 | 0.010871928680147858 | 3600 | 2026-12-15T17:44:25.718Z | listed |
| 610511015 | Wrathful Ego | 4780000 | 30 | 9.63302752293578 | 3600 | 2026-12-15T17:44:25.718Z | listed |
| 610511013 | Wrathful Mind | 3918999 | 19 | 0.48741150618334916 | 3600 | 2026-12-15T17:44:25.718Z | listed |
| 610511014 | Wrathful Will | 3100000 | 52 | 0 | 3600 | 2026-12-15T17:44:25.718Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | ask\_drop\_watch | 366666 | 6 |
| 610610013 | Odyle | ask\_rise\_watch | 7400 | 45 |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_rise\_watch | 689995 | 34 |
| 610511015 | Wrathful Ego | ask\_rise\_watch | 4780000 | 30 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 4666 | 1 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 34500 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 58000 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 3 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 3999 | 4 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 3500 | 2 |
| 610740010 | Ruby Powder | thin\_listing\_risk | 2480 | 4 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
