---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-15T06:44:24.526Z"
x-argyros-observed-at: "2026-12-15T05:44:24.526Z"
x-argyros-expired-after: "2026-12-15T08:44:24.526Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e015c0b25d334adad71e1794242cd5b326482ed28b38bbe6195868b6d2bb767e"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "e40e0c242b69e8ca52f08d52bdeba4c27d1f5a85cf96119c7e9676cf02e9734c"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c5c79b71cb9445269ecf35822468266482a5affcae7c86737382157a7c2db1a7"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "b2b3d00e8011508ef6efe7a12be2a602d10cd7d8cdc2922a61018c13b019fb7a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-15T06:02:18.744801034Z | 2026-12-15T07:02:18.744801034Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-15T05:44:24.526Z. Fetched UTC: 2026-12-15T06:02:20.126739076Z. Reference-only from 2026-12-15T06:44:24.526Z; no immediate purchase advice from 2026-12-15T08:44:24.526Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 850000 | 62 | 0 | 3599 | 2026-12-15T05:44:24.526Z | listed |
| 610511015 | Wrathful Ego | 4349999 | 44 | -2.0270495495495497 | 3599 | 2026-12-15T05:44:24.526Z | listed |
| 610511013 | Wrathful Mind | 3899900 | 66 | 9.856338028169015 | 3599 | 2026-12-15T05:44:24.526Z | listed |
| 610511014 | Wrathful Will | 3158695 | 57 | 0 | 3599 | 2026-12-15T05:44:24.526Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660025 | Sapphire Gemstone | ask\_rise\_watch | 4000 | 7 |
| 610530008 | Artisan's Refining Stone | ask\_drop\_watch | 260000 | 15 |
| 610511013 | Wrathful Mind | ask\_rise\_watch | 3899900 | 66 |
| 610670043 | Azpha | ask\_drop\_watch | 5500 | 11 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 12380 | 4 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 3998 | 3 |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 500000 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 190000 | 3 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 1 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9999 | 2 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
