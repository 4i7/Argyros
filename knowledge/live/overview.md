---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T01:44:23.942Z"
x-argyros-observed-at: "2026-12-19T00:44:23.942Z"
x-argyros-expired-after: "2026-12-19T03:44:23.942Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "66f48aeaa2399d92a444593803fd19410300ad64e562abab62a254ef76c2f449"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "c7eee082ab4d93c57f013d75658bce61796b23d269e6d4566483c8a925462ad2"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "0ae2d988222dfea0498f37a5fb006058ef59b61a6e8f7d3d77530753484dc356"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "26e89e684a341543acb79757316bec1b7a69933caabf299684e88594ca8a5bb9"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T01:02:26.639804047Z | 2026-12-19T02:02:26.639804047Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T00:44:23.942Z. Fetched UTC: 2026-12-19T01:02:27.995912863Z. Reference-only from 2026-12-19T01:44:23.942Z; no immediate purchase advice from 2026-12-19T03:44:23.942Z. Evaluate against the reader's current clock.

Rows: 92; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 942000 | 48 | -0.31746031746031744 | 3596 | 2026-12-19T00:44:23.942Z | listed |
| 610511015 | Wrathful Ego | 3880000 | 60 | 0 | 3596 | 2026-12-19T00:44:23.942Z | listed |
| 610511013 | Wrathful Mind | 3119999 | 40 | 0 | 3596 | 2026-12-19T00:44:23.942Z | listed |
| 610511014 | Wrathful Will | 3000000 | 44 | -12.903214568156718 | 3596 | 2026-12-19T00:44:23.942Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530001 | Refining Stone | ask\_rise\_watch | 635 | 30 |
| 610680054 | Pujery | ask\_drop\_watch | 3000 | 9 |
| 610650012 | Asvata Log | ask\_drop\_watch | 5900 | 12 |
| 610511014 | Wrathful Will | ask\_drop\_watch | 3000000 | 44 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 450000 | 2 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 180000 | 2 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 577777 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49799998 | 1 |
| 610530011 | Raw Leather | thin\_listing\_risk | 6998 | 3 |
| 610620016 | Radiant Orichalcum Ore | thin\_listing\_risk | 950000 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1200000 | 1 |

Showing up to 12 of 26 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
