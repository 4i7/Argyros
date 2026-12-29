---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-29T11:44:23.041Z"
x-argyros-observed-at: "2026-12-29T10:44:23.041Z"
x-argyros-expired-after: "2026-12-29T13:44:23.041Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "309c7260f0af68da94f1c896bfb0315073619ad15d1098b29239feb011ba99ea"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "eab5cedcec84a2ac590dcdf63aaabce16b806b2b5216c5749ff27ece20fda71d"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1a700117962e54f21cbb4c2cb8a5ff34f1260a3c436899da1bddf568354f7c6e"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "8db24e14f99f3bad511f0cc8de7e2442335fc04cd3c4e03528a92f74cf98a2e3"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-29T11:37:40.562783415Z | 2026-12-29T12:37:40.562783415Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-29T10:44:23.041Z. Fetched UTC: 2026-12-29T11:37:41.607643005Z. Reference-only from 2026-12-29T11:44:23.041Z; no immediate purchase advice from 2026-12-29T13:44:23.041Z. Evaluate against the reader's current clock.

Rows: 93; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 48 | -1.5544041450777202 | 3598 | 2026-12-29T10:44:23.041Z | listed |
| 610511015 | Wrathful Ego | 2888880 | 21 | -0.00027692316213020373 | 3598 | 2026-12-29T10:44:23.041Z | listed |
| 610511013 | Wrathful Mind | 2140000 | 14 | 0 | 3598 | 2026-12-29T10:44:23.041Z | listed |
| 610511014 | Wrathful Will | 2600000 | 9 | 0 | 3598 | 2026-12-29T10:44:23.041Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660031 | Pure Sapphire Gemstone | ask\_drop\_watch | 145000 | 39 |
| 610610014 | Fine Odyle | ask\_drop\_watch | 7000 | 41 |
| 610660028 | Fine Sapphire Gemstone | ask\_drop\_watch | 6900 | 15 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1100000 | 2 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 2700 | 1 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 900000 | 1 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 65000000 | 1 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 750 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 190000 | 3 |
| 610670044 | Calendula | thin\_listing\_risk | 4200 | 3 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
