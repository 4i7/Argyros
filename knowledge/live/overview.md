---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-14T13:44:25.669Z"
x-argyros-observed-at: "2026-12-14T12:44:25.669Z"
x-argyros-expired-after: "2026-12-14T15:44:25.669Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "7285584807ab9b3d867c4ba2621f0206356ad801be4d9883132b803c2220ade3"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "985d697e97897ada31ea7063e53bf1446a4c6c0a188a2f50b76886844559720a"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "785b3fb0aba6da59afbd8108ac73f57323e06cff5a318e6e6117fcb666877d11"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "2f54c21e0297574ab5f39cafed70e9e43f622c29062f1c8b5b2b93cb6a0248a2"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-14T13:02:31.604766025Z | 2026-12-14T14:02:31.604766025Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-14T12:44:25.669Z. Fetched UTC: 2026-12-14T13:02:32.838611926Z. Reference-only from 2026-12-14T13:44:25.669Z; no immediate purchase advice from 2026-12-14T15:44:25.669Z. Evaluate against the reader's current clock.

Rows: 87; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 48 | unknown | unknown | 2026-12-14T12:44:25.669Z | listed |
| 610511015 | Wrathful Ego | 4390000 | 45 | unknown | unknown | 2026-12-14T12:44:25.669Z | listed |
| 610511013 | Wrathful Mind | 3939971 | 43 | unknown | unknown | 2026-12-14T12:44:25.669Z | listed |
| 610511014 | Wrathful Will | 3158999 | 52 | unknown | unknown | 2026-12-14T12:44:25.669Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 21886 | 3 |
| 610530014 | Spiritstone | thin\_listing\_risk | 900 | 1 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 2221 | 3 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 144000 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4444 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 13000 | 3 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9999 | 1 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 60000 | 2 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
