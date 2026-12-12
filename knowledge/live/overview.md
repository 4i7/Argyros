---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-12T05:44:22.537Z"
x-argyros-observed-at: "2026-12-12T04:44:22.537Z"
x-argyros-expired-after: "2026-12-12T07:44:22.537Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "331c05a107b4d43a60cfed5566ff0808f4a62247ae2cdc8a28f613bfe6a5dbd2"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "44fad8f44ae683a957046fc2c8a1886b167693e6cf20d6a5948021011cdd5ab4"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c11d665470d7a9cb2c40bec44bf52c34e254b28de91ac0fe2a3ab999608fd883"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "37651db003fc7aff80613a9612be0b59a5318a7def3a8a50aa168b9092ab38eb"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-12T05:02:31.998117237Z | 2026-12-12T06:02:31.998117237Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-12T04:44:22.537Z. Fetched UTC: 2026-12-12T05:02:33.205820393Z. Reference-only from 2026-12-12T05:44:22.537Z; no immediate purchase advice from 2026-12-12T07:44:22.537Z. Evaluate against the reader's current clock.

Rows: 87; listed: 64; listed at this observation: 64; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 880000 | 26 | -2.2222222222222223 | 3598 | 2026-12-12T04:44:22.537Z | listed |
| 610511015 | Wrathful Ego | 4800000 | 66 | 2.369687653021356 | 3598 | 2026-12-12T04:44:22.537Z | listed |
| 610511013 | Wrathful Mind | 4275000 | 37 | 1.7858839288541672 | 3598 | 2026-12-12T04:44:22.537Z | listed |
| 610511014 | Wrathful Will | 3500000 | 72 | -2.4767016840323155 | 3598 | 2026-12-12T04:44:22.537Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 180000 | 26 |
| 600590001 | Balaur's Essence | ask\_drop\_watch | 16977 | 15 |
| 610670043 | Azpha | ask\_drop\_watch | 4500 | 15 |
| 610530011 | Raw Leather | ask\_drop\_watch | 8100 | 18 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 500000 | 1 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 29000 | 4 |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 300000 | 2 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 950000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 900000 | 3 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
