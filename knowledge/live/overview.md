---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T01:44:25.62Z"
x-argyros-observed-at: "2026-12-18T00:44:25.62Z"
x-argyros-expired-after: "2026-12-18T03:44:25.62Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "318a7a6854863110975d7317733b7f580c60276fe2a77c32f3e4d319c6a47aae"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "75895beabbc529e70ffc2e4a732007466282ba3cf9a21c3b52fa733d2c988c90"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "0f4610c9d405d080abef0113384fbf5340451803d068ee8d8ab0ab68fb9faf2c"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "44a11b5b5d914680b701d7f6ea67e0f38e3fde90705a2877dc037cee91738479"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T01:03:06.188261184Z | 2026-12-18T02:03:06.188261184Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T00:44:25.62Z. Fetched UTC: 2026-12-18T01:03:07.175918567Z. Reference-only from 2026-12-18T01:44:25.62Z; no immediate purchase advice from 2026-12-18T03:44:25.62Z. Evaluate against the reader's current clock.

Rows: 92; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 959995 | 28 | unknown | unknown | 2026-12-18T00:44:25.62Z | listed |
| 610511015 | Wrathful Ego | 4111111 | 27 | unknown | unknown | 2026-12-18T00:44:25.62Z | listed |
| 610511013 | Wrathful Mind | 3409990 | 43 | unknown | unknown | 2026-12-18T00:44:25.62Z | listed |
| 610511014 | Wrathful Will | 3750000 | 32 | unknown | unknown | 2026-12-18T00:44:25.62Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 78000000 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 149999 | 2 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1000000 | 4 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5000 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 3800 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 200000 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 2 |
| 610680051 | Raydam | thin\_listing\_risk | 4599 | 2 |
| 610680054 | Pujery | thin\_listing\_risk | 4500 | 4 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 8000 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 70000 | 3 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
