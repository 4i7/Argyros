---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-15T07:44:27.178Z"
x-argyros-observed-at: "2026-12-15T06:44:27.178Z"
x-argyros-expired-after: "2026-12-15T09:44:27.178Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2df097c8e99a6fd7a0ae19d28834126fc80e4e656a6c73e3d9e466a4cd4e8f21"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "cc029a7336dd7fbf6476ce9a543b31e0ffacb0043271fb10705a2b7c1d23eec9"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "b3a40143c6df577f6f7d090af6750fc24bbfcd4ee9138a41f20d709d66ce14a8"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "e703bf4959b795dfc237d57c2388738a44117c8d5d25fdac108ce088339f8adb"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-15T07:35:34.167826104Z | 2026-12-15T08:35:34.167826104Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-15T06:44:27.178Z. Fetched UTC: 2026-12-15T07:35:35.299293052Z. Reference-only from 2026-12-15T07:44:27.178Z; no immediate purchase advice from 2026-12-15T09:44:27.178Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 849000 | 67 | unknown | unknown | 2026-12-15T06:44:27.178Z | listed |
| 610511015 | Wrathful Ego | 4439998 | 41 | unknown | unknown | 2026-12-15T06:44:27.178Z | listed |
| 610511013 | Wrathful Mind | 3899900 | 68 | unknown | unknown | 2026-12-15T06:44:27.178Z | listed |
| 610511014 | Wrathful Will | 3158690 | 65 | unknown | unknown | 2026-12-15T06:44:27.178Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 3000 | 4 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 12380 | 4 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 190000 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 4643 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9998 | 4 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 8900 | 1 |
| 610730022 | Enhanced Thick Balaur Scale | thin\_listing\_risk | 35000 | 4 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 60000 | 2 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 3 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
