---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T10:44:23.615Z"
x-argyros-observed-at: "2026-12-19T09:44:23.615Z"
x-argyros-expired-after: "2026-12-19T12:44:23.615Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "5e6ebc828525be44b4cc623c24a51994225ad82cea3f0e76376b6a61ada35e49"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "981999093aa7e9b80d8fe52db8b68a9781868599f7058735224f6e39a5b91921"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "0655e4783460fdbe47f0851bf4a82ca8b69bb68a810e04dd07faa3a0f1d26ae0"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "5868b7e6c6a642aa64b86fa3ad1ee2b814040be4a00540f2c25d40dbc9673466"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T10:02:37.505151419Z | 2026-12-19T11:02:37.505151419Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T09:44:23.615Z. Fetched UTC: 2026-12-19T10:02:39.164545245Z. Reference-only from 2026-12-19T10:44:23.615Z; no immediate purchase advice from 2026-12-19T12:44:23.615Z. Evaluate against the reader's current clock.

Rows: 92; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 31 | 2.2222222222222223 | 3597 | 2026-12-19T09:44:23.615Z | listed |
| 610511015 | Wrathful Ego | 3869990 | 55 | 4.594324324324324 | 3597 | 2026-12-19T09:44:23.615Z | listed |
| 610511013 | Wrathful Mind | 3050000 | 40 | -1.6128080123948507 | 3597 | 2026-12-19T09:44:23.615Z | listed |
| 610511014 | Wrathful Will | 3450000 | 14 | -1.4285151020086297 | 3597 | 2026-12-19T09:44:23.615Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660033 | Pure Ruby Gemstone | ask\_drop\_watch | 150000 | 5 |
| 610650014 | Fine Asvata Log | ask\_drop\_watch | 11000 | 25 |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 519990 | 16 |
| 610720011 | Strong Leather | ask\_drop\_watch | 15000 | 12 |
| 610660031 | Pure Sapphire Gemstone | ask\_drop\_watch | 190000 | 7 |
| 610650012 | Asvata Log | thin\_listing\_risk | 30000 | 4 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 130000 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 150000 | 3 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 4000 | 3 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 120000 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49799998 | 1 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 75000 | 3 |

Showing up to 12 of 27 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
