---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-14T19:44:27.181Z"
x-argyros-observed-at: "2026-12-14T18:44:27.181Z"
x-argyros-expired-after: "2026-12-14T21:44:27.181Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "1c0c859282d00d1e39f2b70796593eebafe34dc3d17e003535953985092d803b"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "30710180788499d89941f933576cbf886c76da3ba53a7703c92adf18d7cdeae9"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "24f881ca32611ee3107af494d91250a99e28367ec2590c07cc580a7e8f99d6e9"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "58b0fd37b16144c7732408830a71c6434238f460d28029d8ca79f37a484eade1"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-14T19:02:28.034286865Z | 2026-12-14T20:02:28.034286865Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-14T18:44:27.181Z. Fetched UTC: 2026-12-14T19:02:29.943543923Z. Reference-only from 2026-12-14T19:44:27.181Z; no immediate purchase advice from 2026-12-14T21:44:27.181Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 899999 | 45 | unknown | unknown | 2026-12-14T18:44:27.181Z | listed |
| 610511015 | Wrathful Ego | 4400000 | 43 | unknown | unknown | 2026-12-14T18:44:27.181Z | listed |
| 610511013 | Wrathful Mind | 3918993 | 71 | unknown | unknown | 2026-12-14T18:44:27.181Z | listed |
| 610511014 | Wrathful Will | 3090000 | 49 | unknown | unknown | 2026-12-14T18:44:27.181Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 399999 | 2 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 2500 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 143888 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4443 | 3 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 13000 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9999 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 59999 | 3 |
| 610730024 | Enhanced Durable Balaur Scale | thin\_listing\_risk | 60000 | 3 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
