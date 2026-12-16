---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T07:44:24.347Z"
x-argyros-observed-at: "2026-12-16T06:44:24.347Z"
x-argyros-expired-after: "2026-12-16T09:44:24.347Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "38bd8970dc964a760260c22829b29958dff20db8386f734b5b5b7511266781cb"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "069495674c29c1524ef334324fb0cac4bdf0fc67b4787ef2ea6cf63095cde0d1"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1edb4d915ae1db99c73341cd278d81099471df5b6877a1b20cd8b28acab8703b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "255c842beb6a47fa53b88fc8d1dd537bc28c464b1e984680713d5797ea467563"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T07:02:27.695222922Z | 2026-12-16T08:02:27.695222922Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-16T06:44:24.347Z. Fetched UTC: 2026-12-16T07:02:28.669460446Z. Reference-only from 2026-12-16T07:44:24.347Z; no immediate purchase advice from 2026-12-16T09:44:24.347Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 970000 | 43 | 0.00010309288978648432 | 3599 | 2026-12-16T06:44:24.347Z | listed |
| 610511015 | Wrathful Ego | 4299999 | 40 | -0.00002325581395348837 | 3599 | 2026-12-16T06:44:24.347Z | listed |
| 610511013 | Wrathful Mind | 3939971 | 21 | 0.00002538090391551205 | 3599 | 2026-12-16T06:44:24.347Z | listed |
| 610511014 | Wrathful Will | 3099995 | 62 | 0 | 3599 | 2026-12-16T06:44:24.347Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660032 | Pure Diamond Gemstone | ask\_rise\_watch | 160000 | 6 |
| 610680054 | Pujery | ask\_drop\_watch | 5300 | 13 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999999 | 4 |
| 610680050 | Ohkra | thin\_listing\_risk | 5299 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 9500 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 25000 | 1 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 34500 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 58000 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 100 | 2 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 5000 | 3 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
