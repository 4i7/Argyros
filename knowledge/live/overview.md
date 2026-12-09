---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-09T00:44:27.235Z"
x-argyros-observed-at: "2026-12-08T23:44:27.235Z"
x-argyros-expired-after: "2026-12-09T02:44:27.235Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b40c3981a0e4ef0aeeb0ff0f4888274eef5931d6b9ea873cbe6752939c85aa72"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "b2928121dce138459be60681afa5ef452ded9edc1f5b3e87e1b567ceab25f17f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "833d90a68a2307c71a2152a1958655af5339cb87c372c3f2d208f337650c4638"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "899126068b3c6e0212f6201196b2b89c25bb55d2ee1dad9c10646e74cbca3f33"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-09T00:18:53.398539716Z | 2026-12-09T01:18:53.398539716Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-08T23:44:27.235Z. Fetched UTC: 2026-12-09T00:18:54.806839777Z. Reference-only from 2026-12-09T00:44:27.235Z; no immediate purchase advice from 2026-12-09T02:44:27.235Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 849999 | 59 | unknown | unknown | 2026-12-08T23:44:27.235Z | listed |
| 610511015 | Wrathful Ego | 4950000 | 49 | unknown | unknown | 2026-12-08T23:44:27.235Z | listed |
| 610511013 | Wrathful Mind | 5000000 | 3 | unknown | unknown | 2026-12-08T23:44:27.235Z | listed |
| 610511014 | Wrathful Will | 3250000 | 47 | unknown | unknown | 2026-12-08T23:44:27.235Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 499999 | 4 |
| 610511013 | Wrathful Mind | thin\_listing\_risk | 5000000 | 3 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 66000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 49999 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 32998 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 4888 | 4 |
| 610730021 | Ruby Decoration | thin\_listing\_risk | 5800 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 46999 | 1 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 500 | 3 |
| 610740008 | Sapphire Powder | thin\_listing\_risk | 4300 | 3 |
| 610740009 | Diamond Powder | thin\_listing\_risk | 3500 | 2 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 4000 | 4 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
