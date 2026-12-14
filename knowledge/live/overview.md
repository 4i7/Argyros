---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-14T10:44:26.055Z"
x-argyros-observed-at: "2026-12-14T09:44:26.055Z"
x-argyros-expired-after: "2026-12-14T12:44:26.055Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e44ef274c72f076869240033691bc86d53b7d924163d46f1b4381b361a7112cd"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "89403d79976c4841d2a100262472c2200122a0abc649fdf4caf851ca39bced6a"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "98dd0c4ba6e5d97de4790cd80da583ce30b741cee440ccaebee7c37a8383b09f"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "fbb74393283b8c113974bcc87df36d75276cb210e130d737a98f0b8f34c3c467"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-14T09:58:14.735324204Z | 2026-12-14T10:58:14.735324204Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-14T09:44:26.055Z. Fetched UTC: 2026-12-14T09:58:15.822908364Z. Reference-only from 2026-12-14T10:44:26.055Z; no immediate purchase advice from 2026-12-14T12:44:26.055Z. Evaluate against the reader's current clock.

Rows: 87; listed: 73; listed at this observation: 73; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 940000 | 69 | unknown | unknown | 2026-12-14T09:44:26.055Z | listed |
| 610511015 | Wrathful Ego | 4397987 | 81 | unknown | unknown | 2026-12-14T09:44:26.055Z | listed |
| 610511013 | Wrathful Mind | 3939980 | 39 | unknown | unknown | 2026-12-14T09:44:26.055Z | listed |
| 610511014 | Wrathful Will | 3158998 | 54 | unknown | unknown | 2026-12-14T09:44:26.055Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530014 | Spiritstone | thin\_listing\_risk | 900 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 144000 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 4444 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 2 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 13000 | 3 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9997 | 2 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 60000 | 3 |
| 610740001 | Spiritstone Powder | thin\_listing\_risk | 555 | 1 |

Showing up to 12 of 15 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
