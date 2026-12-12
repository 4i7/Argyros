---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-12T01:44:26.054Z"
x-argyros-observed-at: "2026-12-12T00:44:26.054Z"
x-argyros-expired-after: "2026-12-12T03:44:26.054Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b89c57e3b663775785afd18063acdc03919b6aaa5efbb58eb521ca48b9cd3394"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "52475027e745614ddc742b0dfa0643ca845254a0db83e2b2b16e492a9cdab1b1"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "575007b238ffbadb96edc1fe32c64daffb4ef03279bdb52c813c6de548841140"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "177c4a242216f9a4ddf75541e964efdf43c74a29ab33b525d14dab67a7a4de0a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-12T01:27:38.809047025Z | 2026-12-12T02:27:38.809047025Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-12T00:44:26.054Z. Fetched UTC: 2026-12-12T01:27:40.036378128Z. Reference-only from 2026-12-12T01:44:26.054Z; no immediate purchase advice from 2026-12-12T03:44:26.054Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 880000 | 19 | unknown | unknown | 2026-12-12T00:44:26.054Z | listed |
| 610511015 | Wrathful Ego | 4688883 | 77 | unknown | unknown | 2026-12-12T00:44:26.054Z | listed |
| 610511013 | Wrathful Mind | 4200000 | 51 | unknown | unknown | 2026-12-12T00:44:26.054Z | listed |
| 610511014 | Wrathful Will | 3588880 | 63 | unknown | unknown | 2026-12-12T00:44:26.054Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 900000 | 3 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 12500 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 6000 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 20000 | 1 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 40000 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 69876 | 3 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 7500 | 2 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 249 | 4 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
