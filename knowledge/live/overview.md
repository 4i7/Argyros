---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-05T12:10:50.283Z"
x-argyros-observed-at: "2026-12-05T11:10:50.283Z"
x-argyros-expired-after: "2026-12-05T14:10:50.283Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "4db2cb4c7009938059eba0df2e44bb02ddeaac10bf275a29e3a2d2f4fd540132"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "5d1b602431bfc1ee03b0d161027661507ad602c25e3be93b6edd9db6fa703ad7"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "4c747f16931a77fa5a42a3951b4a9d3be72d11f7c5d330f1a59fee969fc252f0"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "973e403dfcab244e03fedd01f3d897e3c80156d1c1bb3de0b1e6923eabb7ac83"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-05T11:17:28.873859056Z | 2026-12-05T12:17:28.873859056Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T11:10:50.283Z. Fetched UTC: 2026-12-05T11:17:33.702121657Z. Reference-only from 2026-12-05T12:10:50.283Z; no immediate purchase advice from 2026-12-05T14:10:50.283Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 930000 | 22 | -1.5873015873015872 | 3597 | 2026-12-05T11:10:50.283Z | listed |
| 610511015 | Wrathful Ego | 4649999 | 35 | -0.00002150537634408602 | 3597 | 2026-12-05T11:10:50.283Z | listed |
| 610511013 | Wrathful Mind | 4099995 | 66 | -0.00012195121951219512 | 3597 | 2026-12-05T11:10:50.283Z | listed |
| 610511014 | Wrathful Will | 3333000 | 64 | 1 | 3597 | 2026-12-05T11:10:50.283Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620013 | Orichalcum Ore | ask\_rise\_watch | 6000 | 7 |
| 610512002 | Soft Balaur Meat | ask\_rise\_watch | 6980 | 15 |
| 610610014 | Fine Odyle | ask\_drop\_watch | 10000 | 25 |
| 610620014 | Fine Orichalcum Ore | ask\_drop\_watch | 5000 | 7 |
| 610610015 | Pure Odyle | ask\_drop\_watch | 145000 | 22 |
| 610660030 | Fine Ruby Gemstone | ask\_drop\_watch | 13200 | 10 |
| 610650012 | Asvata Log | ask\_drop\_watch | 6399 | 5 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 21211231 | 1 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 1100000 | 3 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 200000 | 4 |
| 610660028 | Fine Sapphire Gemstone | thin\_listing\_risk | 9990 | 4 |
| 610530014 | Spiritstone | thin\_listing\_risk | 694 | 2 |

Showing up to 12 of 24 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
