---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T19:44:25.896Z"
x-argyros-observed-at: "2026-12-18T18:44:25.896Z"
x-argyros-expired-after: "2026-12-18T21:44:25.896Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "1af9b91f536280c4f3a939b4e0bbe983cc662ef7e1458b83b4f93195ef916b97"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "a7c903ec3b0d59e4bf34b5775e17b56545e27da45aff540dbd5a1d0f6454af89"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "08e88948cb9a51853b21563a8fc5a437eab489166c2f9d7b761a19920492d323"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "a7276a0e84670461338af15f02b1ac3614abd8250c6f671e4fcd9bc5b9880b93"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T19:02:28.540451612Z | 2026-12-18T20:02:28.540451612Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T18:44:25.896Z. Fetched UTC: 2026-12-18T19:02:30.027043925Z. Reference-only from 2026-12-18T19:44:25.896Z; no immediate purchase advice from 2026-12-18T21:44:25.896Z. Evaluate against the reader's current clock.

Rows: 92; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 33 | unknown | unknown | 2026-12-18T18:44:25.896Z | listed |
| 610511015 | Wrathful Ego | 3899889 | 48 | unknown | unknown | 2026-12-18T18:44:25.896Z | listed |
| 610511013 | Wrathful Mind | 3100000 | 47 | unknown | unknown | 2026-12-18T18:44:25.896Z | listed |
| 610511014 | Wrathful Will | 3499998 | 27 | unknown | unknown | 2026-12-18T18:44:25.896Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 580000 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49799998 | 2 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 5000 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 950000 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 4000 | 2 |
| 610670043 | Azpha | thin\_listing\_risk | 6700 | 3 |
| 610670044 | Calendula | thin\_listing\_risk | 4490 | 2 |
| 610680053 | Conide | thin\_listing\_risk | 4100 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 70000 | 4 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 53000 | 2 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 1221231 | 2 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
