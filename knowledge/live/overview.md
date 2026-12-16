---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-16T00:44:24.34Z"
x-argyros-observed-at: "2026-12-15T23:44:24.34Z"
x-argyros-expired-after: "2026-12-16T02:44:24.34Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e0fb7daa0dc0356a6a53ee3fc093cebcc3b6a8a5eae395c119289950eacbbac3"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "e9a2d8bd28c2bfdc17f694a590d47200336a6c46daa67450366dcbd99a7ae3a0"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "850cf0ca44065eed2992fd349f689a108958f94ca0bea2b15fe2a019ac5ee254"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "0c317d1b55b2289d2af037e1f56eda7ea56ecee4b76f8c1ce3a8e4c22e52bedd"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-16T00:02:25.974233886Z | 2026-12-16T01:02:25.974233886Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-15T23:44:24.34Z. Fetched UTC: 2026-12-16T00:02:27.724821674Z. Reference-only from 2026-12-16T00:44:24.34Z; no immediate purchase advice from 2026-12-16T02:44:24.34Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 37 | unknown | unknown | 2026-12-15T23:44:24.34Z | listed |
| 610511015 | Wrathful Ego | 4779980 | 32 | unknown | unknown | 2026-12-15T23:44:24.34Z | listed |
| 610511013 | Wrathful Mind | 3918990 | 22 | unknown | unknown | 2026-12-15T23:44:24.34Z | listed |
| 610511014 | Wrathful Will | 3100000 | 53 | unknown | unknown | 2026-12-15T23:44:24.34Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 4999 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 950000 | 4 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 999999 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 4666 | 1 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 34500 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 58000 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 1 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 3999 | 4 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 3500 | 2 |
| 610740010 | Ruby Powder | thin\_listing\_risk | 2480 | 3 |

Showing up to 12 of 11 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
