---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T17:44:25.848Z"
x-argyros-observed-at: "2026-12-20T16:44:25.848Z"
x-argyros-expired-after: "2026-12-20T19:44:25.848Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "f48b95476720bf697ae354edd1055b9a27456f6a754dd4d649833f2603f60a9b"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "7bea0a3c62f66e7ca071077fb6558d960d98c99965c12ef01d25dc56e4309c7a"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "9561eb69e6a052ebd9ab2c113ed8faaf93c2892b05be53f00ff199b8bed68ec7"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "099b2ee55255edd0c4bfd28bec56898e38a8b469428415c73e2919aa46171fbf"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T17:02:27.897970525Z | 2026-12-20T18:02:27.897970525Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T16:44:25.848Z. Fetched UTC: 2026-12-20T17:02:28.939105984Z. Reference-only from 2026-12-20T17:44:25.848Z; no immediate purchase advice from 2026-12-20T19:44:25.848Z. Evaluate against the reader's current clock.

Rows: 92; listed: 62; listed at this observation: 62; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 988000 | 42 | unknown | unknown | 2026-12-20T16:44:25.848Z | listed |
| 610511015 | Wrathful Ego | 3250000 | 50 | unknown | unknown | 2026-12-20T16:44:25.848Z | listed |
| 610511013 | Wrathful Mind | 2733333 | 39 | unknown | unknown | 2026-12-20T16:44:25.848Z | listed |
| 610511014 | Wrathful Will | 3100000 | 29 | unknown | unknown | 2026-12-20T16:44:25.848Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530011 | Raw Leather | thin\_listing\_risk | 8887 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650012 | Asvata Log | thin\_listing\_risk | 7999 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 190000 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 5200 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 3500 | 4 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 9000 | 2 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 119989 | 4 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 18000 | 2 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 17000 | 1 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9500 | 2 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
