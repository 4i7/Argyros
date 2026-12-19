---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T22:44:25.614Z"
x-argyros-observed-at: "2026-12-19T21:44:25.614Z"
x-argyros-expired-after: "2026-12-20T00:44:25.614Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "1b958735dfe6891b0e779f99b2b1c89e67c8cc61be2bd095c27c2fb0ff1b9dea"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "5c68255f63f2dbb3be893ceea9ff5a41dbb36601e20e31660ded69943779e838"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "61ecc72348ee98254e87945651f53c51af62d7b42a7d31b6deb06f4440b2cb55"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "4d6f74d5f513f6adfde5b5131886558817e5fe56221af9d29bc10dbe622118ac"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T22:02:24.868475553Z | 2026-12-19T23:02:24.868475553Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T21:44:25.614Z. Fetched UTC: 2026-12-19T22:02:26.088183744Z. Reference-only from 2026-12-19T22:44:25.614Z; no immediate purchase advice from 2026-12-20T00:44:25.614Z. Evaluate against the reader's current clock.

Rows: 92; listed: 63; listed at this observation: 63; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 45 | unknown | unknown | 2026-12-19T21:44:25.614Z | listed |
| 610511015 | Wrathful Ego | 3719998 | 68 | unknown | unknown | 2026-12-19T21:44:25.614Z | listed |
| 610511013 | Wrathful Mind | 2890000 | 46 | unknown | unknown | 2026-12-19T21:44:25.614Z | listed |
| 610511014 | Wrathful Will | 3499997 | 13 | unknown | unknown | 2026-12-19T21:44:25.614Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1290000 | 1 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 848000 | 4 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7440 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 2299 | 3 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2798 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660025 | Sapphire Gemstone | thin\_listing\_risk | 6999 | 4 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5486 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 3500 | 2 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 233333 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 994888 | 2 |
| 610670043 | Azpha | thin\_listing\_risk | 6680 | 4 |

Showing up to 12 of 23 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
