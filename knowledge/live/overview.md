---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-03T17:10:51.452Z"
x-argyros-observed-at: "2026-12-03T16:10:51.452Z"
x-argyros-expired-after: "2026-12-03T19:10:51.452Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "34333c30cdca481533adb9fd746132a55d079b7b3703dd3996da99bd1fa6411a"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "b3ae1ca07c376e68c8da80e730f29ac04c56f6be2498f63fca3c977f7fb36ce8"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "b01ede598661f1cb1c0e266733222b55fd5793d78138dcb6c75c6d2af924f42d"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "8c40149f67f01625942d1f5fcbaac8ca8314b995842f3d1690f2d448cdfb34aa"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-03T16:29:26.838632608Z | 2026-12-03T17:29:26.838632608Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-03T16:10:51.452Z. Fetched UTC: 2026-12-03T16:29:30.712212195Z. Reference-only from 2026-12-03T17:10:51.452Z; no immediate purchase advice from 2026-12-03T19:10:51.452Z. Evaluate against the reader's current clock.

Rows: 87; listed: 77; listed at this observation: 77; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 760000 | 53 | -2.5641025641025643 | 3598 | 2026-12-03T16:10:51.452Z | listed |
| 610511015 | Wrathful Ego | 4669999 | 80 | -0.000021413276231263384 | 3598 | 2026-12-03T16:10:51.452Z | listed |
| 610511013 | Wrathful Mind | 4400000 | 77 | 3.5294117647058822 | 3598 | 2026-12-03T16:10:51.452Z | listed |
| 610511014 | Wrathful Will | 3488848 | 70 | 3.220355029585799 | 3598 | 2026-12-03T16:10:51.452Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 12000 | 2 |
| 610740015 | Magic Crystal | thin\_listing\_risk | 500 | 4 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 630000 | 1 |
| 610680053 | Conide | thin\_listing\_risk | 5987 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 439 | 1 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 850000 | 4 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 189992 | 4 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 44999 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 2 |
| 610650015 | Pure Yggdrasil Log | thin\_listing\_risk | 500 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 350000 | 1 |

Showing up to 12 of 42 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
