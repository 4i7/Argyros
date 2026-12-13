---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-13T22:44:27.137Z"
x-argyros-observed-at: "2026-12-13T21:44:27.137Z"
x-argyros-expired-after: "2026-12-14T00:44:27.137Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "c9183895f30518107b0d588c7f3b7af3a9605d02361ddcbfc6dc3c35de803b03"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "8bee9aaa9ac0ddd3154950fff5995ec771f9dd24cac69c25144fdda2df5b8796"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c6fa16040bcda9f69a5c55b380acf9a745d2368472fbdff2561a5921e0a893e9"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "0f70b8c478f07a90aa8a0492746dce489eab7f6b41ad623db1d2f5ca070e303c"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-13T21:59:52.920249078Z | 2026-12-13T22:59:52.920249078Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-13T21:44:27.137Z. Fetched UTC: 2026-12-13T21:59:53.955421223Z. Reference-only from 2026-12-13T22:44:27.137Z; no immediate purchase advice from 2026-12-14T00:44:27.137Z. Evaluate against the reader's current clock.

Rows: 87; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 966666 | 39 | unknown | unknown | 2026-12-13T21:44:27.137Z | listed |
| 610511015 | Wrathful Ego | 4766666 | 60 | unknown | unknown | 2026-12-13T21:44:27.137Z | listed |
| 610511013 | Wrathful Mind | 3939975 | 79 | unknown | unknown | 2026-12-13T21:44:27.137Z | listed |
| 610511014 | Wrathful Will | 3200000 | 55 | unknown | unknown | 2026-12-13T21:44:27.137Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 144444 | 3 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1149999 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4444 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 6850 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 2 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |
| 610710011 | Tanned Durable Balaur Leather | thin\_listing\_risk | 55000 | 2 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9999 | 1 |
| 610730023 | Enhanced Hard Balaur Scale | thin\_listing\_risk | 60000 | 2 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
