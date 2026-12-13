---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-13T06:44:24.758Z"
x-argyros-observed-at: "2026-12-13T05:44:24.758Z"
x-argyros-expired-after: "2026-12-13T08:44:24.758Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "0f531f13c0642be9e5467bcd2ebad55534bcbaf37b60616473ed36770ba8c795"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "0716cf6fa543a5347b2bdc6392b949cd29b8f6c88c1aad4b9f3b36a543eeee1a"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "4a5f275b0f152792b2b11ccbc4cfb88f7d3269e54beca822e2aacaab27bd3103"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "1c256224709ff19cc6f335bd602b67db9bccd144b4b9c07bffc44dbb488d7e9b"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-13T06:23:59.193301428Z | 2026-12-13T07:23:59.193301428Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-13T05:44:24.758Z. Fetched UTC: 2026-12-13T06:24:00.484979857Z. Reference-only from 2026-12-13T06:44:24.758Z; no immediate purchase advice from 2026-12-13T08:44:24.758Z. Evaluate against the reader's current clock.

Rows: 87; listed: 67; listed at this observation: 67; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 919999 | 27 | unknown | unknown | 2026-12-13T05:44:24.758Z | listed |
| 610511015 | Wrathful Ego | 4749999 | 69 | unknown | unknown | 2026-12-13T05:44:24.758Z | listed |
| 610511013 | Wrathful Mind | 3999999 | 74 | unknown | unknown | 2026-12-13T05:44:24.758Z | listed |
| 610511014 | Wrathful Will | 3229992 | 45 | unknown | unknown | 2026-12-13T05:44:24.758Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 359990 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 11500 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 154998 | 3 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 165000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 1050000 | 3 |
| 610670043 | Azpha | thin\_listing\_risk | 6200 | 4 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 2 |
| 610680053 | Conide | thin\_listing\_risk | 4300 | 4 |
| 610680054 | Pujery | thin\_listing\_risk | 6000 | 1 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
