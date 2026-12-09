---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-09T15:44:26.03Z"
x-argyros-observed-at: "2026-12-09T14:44:26.03Z"
x-argyros-expired-after: "2026-12-09T17:44:26.03Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "30d849ec26f9161aca3512fa31bb82f6dae08f54f2e901550354b8e7f98acb60"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "ed11d1d3c63875a7168c5f2efcc8c5f2c687c5c6e3d300ae056acf5c45249b9b"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "57eeec13546c655dedf72c3b2a9c6820cb4ef01513f0064ad87a49f442045683"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "9568cfacfd9d18bf236cd8e86cec560116521078ad1fe7a17411798cfa04635b"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-09T15:02:30.551071241Z | 2026-12-09T16:02:30.551071241Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-09T14:44:26.03Z. Fetched UTC: 2026-12-09T15:02:31.23346173Z. Reference-only from 2026-12-09T15:44:26.03Z; no immediate purchase advice from 2026-12-09T17:44:26.03Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 849998 | 49 | unknown | unknown | 2026-12-09T14:44:26.03Z | listed |
| 610511015 | Wrathful Ego | 5000000 | 52 | unknown | unknown | 2026-12-09T14:44:26.03Z | listed |
| 610511013 | Wrathful Mind | 4698997 | 18 | unknown | unknown | 2026-12-09T14:44:26.03Z | listed |
| 610511014 | Wrathful Will | 3539995 | 6 | unknown | unknown | 2026-12-09T14:44:26.03Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 19998 | 2 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 349890 | 2 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7200 | 2 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 679 | 4 |
| 610680050 | Ohkra | thin\_listing\_risk | 4100 | 2 |
| 610680054 | Pujery | thin\_listing\_risk | 6500 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33332 | 3 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 4 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 48999 | 3 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 15000 | 4 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 4888 | 2 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 5800 | 2 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
