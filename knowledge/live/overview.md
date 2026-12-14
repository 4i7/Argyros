---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-14T11:44:25.626Z"
x-argyros-observed-at: "2026-12-14T10:44:25.626Z"
x-argyros-expired-after: "2026-12-14T13:44:25.626Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "7dc64297c0bc73f53f9e648ecae14008290dc1616c742b5d51795de5a29fa89f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "3275ef5c5b8b763aa4f8883e2092d837b03a697b1b0d72deed1d6d13a05849f6"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "7a0c1e40a0c31807970fe1e8f41ea0258a3a2959c42230578bcff52e205c810b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "6b80d7f9172b5a6d54f641c9fbf2f11150bc03d380f56b612b63ecca846b5c12"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-14T11:02:32.350824266Z | 2026-12-14T12:02:32.350824266Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-14T10:44:25.626Z. Fetched UTC: 2026-12-14T11:02:33.860421086Z. Reference-only from 2026-12-14T11:44:25.626Z; no immediate purchase advice from 2026-12-14T13:44:25.626Z. Evaluate against the reader's current clock.

Rows: 87; listed: 73; listed at this observation: 73; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 978888 | 57 | 4.137021276595744 | 3600 | 2026-12-14T10:44:25.626Z | listed |
| 610511015 | Wrathful Ego | 4397987 | 72 | 0 | 3600 | 2026-12-14T10:44:25.626Z | listed |
| 610511013 | Wrathful Mind | 3939980 | 41 | 0 | 3600 | 2026-12-14T10:44:25.626Z | listed |
| 610511014 | Wrathful Will | 3158996 | 56 | -0.00006331121450535898 | 3600 | 2026-12-14T10:44:25.626Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610610014 | Fine Odyle | ask\_drop\_watch | 10500 | 50 |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_rise\_watch | 690000 | 44 |
| 610680054 | Pujery | thin\_listing\_risk | 6849 | 4 |
| 610530014 | Spiritstone | thin\_listing\_risk | 900 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 144000 | 2 |
| 610680051 | Raydam | thin\_listing\_risk | 4444 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 2 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 13000 | 3 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
