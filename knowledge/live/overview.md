---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-05T23:44:25.289Z"
x-argyros-observed-at: "2026-12-05T22:44:25.289Z"
x-argyros-expired-after: "2026-12-06T01:44:25.289Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "520efb78c27038942eb814c28038f13f6b3e0a28b149213dc1c10e6f64e4e884"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "12b50cb36e094fc5bed6cfacfc04e73b2656fd9635b08d685bbebb503ffd5e7a"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "05b313893c01affe218881fa150f12f71d9619f8ac7d5e6a341698de555c18b0"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "60fcb58e3e8456332ee9ddf5edc917dca824bdfe9e55cb1f999a0b22e833627d"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-05T23:28:19.550831886Z | 2026-12-06T00:28:19.550831886Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T22:44:25.289Z. Fetched UTC: 2026-12-05T23:28:20.64630597Z. Reference-only from 2026-12-05T23:44:25.289Z; no immediate purchase advice from 2026-12-06T01:44:25.289Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899999 | 33 | unknown | unknown | 2026-12-05T22:44:25.289Z | listed |
| 610511015 | Wrathful Ego | 4699900 | 25 | unknown | unknown | 2026-12-05T22:44:25.289Z | listed |
| 610511013 | Wrathful Mind | 4700000 | 14 | unknown | unknown | 2026-12-05T22:44:25.289Z | listed |
| 610511014 | Wrathful Will | 3599996 | 56 | unknown | unknown | 2026-12-05T22:44:25.289Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 25897 | 1 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 280000 | 4 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 210000 | 3 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 1 |
| 610680043 | Coriolus | thin\_listing\_risk | 4999 | 2 |
| 610680053 | Conide | thin\_listing\_risk | 5888 | 1 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 6000 | 3 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33333 | 4 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 9900 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 49997 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 49997 | 2 |

Showing up to 12 of 12 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
