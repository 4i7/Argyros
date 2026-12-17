---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-17T02:44:24.841Z"
x-argyros-observed-at: "2026-12-17T01:44:24.841Z"
x-argyros-expired-after: "2026-12-17T04:44:24.841Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "b762854856e1af69f3879b6e3fd706bb8bc376c418f61ac74e3d998ad43d7912"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "cb42647a05156713b21b344c7f9374da35eb8a6f82df23d125c6bd9bcfdc8525"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "73fe211140749b18f20ef572c3f10237feb001caaa5ab0cec97b8cf8fce5b954"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "3f5f044b656c24e28c085082242606f1c5fd82847dfe6f7b8e58c970f00b5cca"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-17T02:02:25.654002807Z | 2026-12-17T03:02:25.654002807Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-17T01:44:24.841Z. Fetched UTC: 2026-12-17T02:02:26.731996401Z. Reference-only from 2026-12-17T02:44:24.841Z; no immediate purchase advice from 2026-12-17T04:44:24.841Z. Evaluate against the reader's current clock.

Rows: 91; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 93; accepted: 91; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 46 | unknown | unknown | 2026-12-17T01:44:24.841Z | listed |
| 610511015 | Wrathful Ego | 4689999 | 6 | unknown | unknown | 2026-12-17T01:44:24.841Z | listed |
| 610511013 | Wrathful Mind | 3666665 | 15 | unknown | unknown | 2026-12-17T01:44:24.841Z | listed |
| 610511014 | Wrathful Will | 3400000 | 3 | unknown | unknown | 2026-12-17T01:44:24.841Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 1350000 | 3 |
| 610511014 | Wrathful Will | thin\_listing\_risk | 3400000 | 3 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 21211231 | 1 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 39800 | 2 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 160000 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 7800 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 6600 | 4 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 170000 | 2 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 170000 | 3 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 155555 | 2 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 977777 | 3 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
