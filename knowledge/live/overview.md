---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T06:44:23.227Z"
x-argyros-observed-at: "2026-12-20T05:44:23.227Z"
x-argyros-expired-after: "2026-12-20T08:44:23.227Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "695aff0d6c8a78523888706b466342d5cfcfc98ee3aa81c903aef4f522093b93"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "96d448da43af6595c0fd65c0a5428c3d162a418d936ef00fb025c1255ce6e632"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "6e66e9d1ad8f2d00677c60edcb21e7f4c0be3ef9fff5cdc8a730df69f5e41863"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "d8a76497ab5abbe0aa5b96c7212705759ca95385c8de6f55a789e3a19ee6f0ea"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T06:02:35.636246048Z | 2026-12-20T07:02:35.636246048Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T05:44:23.227Z. Fetched UTC: 2026-12-20T06:02:37.5192215Z. Reference-only from 2026-12-20T06:44:23.227Z; no immediate purchase advice from 2026-12-20T08:44:23.227Z. Evaluate against the reader's current clock.

Rows: 92; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 72 | -3.061224489795918 | 3598 | 2026-12-20T05:44:23.227Z | listed |
| 610511015 | Wrathful Ego | 3555555 | 64 | -3.9039189189189187 | 3598 | 2026-12-20T05:44:23.227Z | listed |
| 610511013 | Wrathful Mind | 2890000 | 29 | -0.3448275862068966 | 3598 | 2026-12-20T05:44:23.227Z | listed |
| 610511014 | Wrathful Will | 3299999 | 24 | -5.413963081625481 | 3598 | 2026-12-20T05:44:23.227Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650014 | Fine Asvata Log | ask\_rise\_watch | 13999 | 19 |
| 602460001 | Sealed Black Fragment Wings | ask\_rise\_watch | 599999 | 10 |
| 610660033 | Pure Ruby Gemstone | ask\_drop\_watch | 250000 | 12 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1289999 | 3 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 848000 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 3980 | 1 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2500 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 9450 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 1 |
| 610680050 | Ohkra | thin\_listing\_risk | 4800 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 5700 | 4 |

Showing up to 12 of 23 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
