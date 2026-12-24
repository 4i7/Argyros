---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-24T21:44:24.551Z"
x-argyros-observed-at: "2026-12-24T20:44:24.551Z"
x-argyros-expired-after: "2026-12-24T23:44:24.551Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "ea0821d53ae70dc71a0c7b38dbae38a0d60fa3e5cf58ad8de7b951f1df7625e4"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "cd5befa58ec940fe93d06c97f3c8474cbd72b2938cf2c4a36ce53059e9aea951"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "4f84f930070ba0f14c95c22a2896e456afd9699320518393c0958c0877c6f27a"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "ea691e6435a9de2a9f7247b63743ca788234187fb4662c7d17bbef11cac71e08"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-24T21:30:40.191146353Z | 2026-12-24T22:30:40.191146353Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-24T20:44:24.551Z. Fetched UTC: 2026-12-24T21:30:41.220986172Z. Reference-only from 2026-12-24T21:44:24.551Z; no immediate purchase advice from 2026-12-24T23:44:24.551Z. Evaluate against the reader's current clock.

Rows: 93; listed: 64; listed at this observation: 64; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1100000 | 4 | 19.565217391304348 | 3599 | 2026-12-24T20:44:24.551Z | listed |
| 610511015 | Wrathful Ego | 3090000 | 38 | -0.3225806451612903 | 3599 | 2026-12-24T20:44:24.551Z | listed |
| 610511013 | Wrathful Mind | 2200000 | 48 | -0.9008562616469648 | 3599 | 2026-12-24T20:44:24.551Z | listed |
| 610511014 | Wrathful Will | 2849999 | 44 | 0 | 3599 | 2026-12-24T20:44:24.551Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531001 | Fresh Raw Meat | ask\_drop\_watch | 755 | 18 |
| 602460005 | Sealed Kromede Wings | ask\_drop\_watch | 500000 | 24 |
| 610530008 | Artisan's Refining Stone | ask\_drop\_watch | 480000 | 15 |
| 610610013 | Odyle | ask\_drop\_watch | 4000 | 156 |
| 610610016 | Radiant Odyle | thin\_listing\_risk | 1100000 | 4 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 645000 | 3 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 980000 | 4 |
| 610530001 | Refining Stone | thin\_listing\_risk | 998 | 4 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1780 | 1 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 3400 | 3 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 10000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 999999 | 1 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
