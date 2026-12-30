---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-30T07:44:24.375Z"
x-argyros-observed-at: "2026-12-30T06:44:24.375Z"
x-argyros-expired-after: "2026-12-30T09:44:24.375Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "a38d6a52bd12ddf3d959356eec0864d3f9f0f26671fd8475f3da4680e91951df"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "fd22293adb7ccafe20f4b08eb034658e61773f6737659abdf95bbd626ec7b5a0"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "1ab5f023c20a9f2ddbd96cd5a062430026fbefa1846eac444cb8db9797254e52"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "2c2415be6407d74ba1411d774cbabd631051feb3a6169841bc1ad72156ed61e5"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-30T07:13:35.709839765Z | 2026-12-30T08:13:35.709839765Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-30T06:44:24.375Z. Fetched UTC: 2026-12-30T07:13:37.140606587Z. Reference-only from 2026-12-30T07:44:24.375Z; no immediate purchase advice from 2026-12-30T09:44:24.375Z. Evaluate against the reader's current clock.

Rows: 93; listed: 74; listed at this observation: 74; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 970000 | 47 | 2.1052631578947367 | 3599 | 2026-12-30T06:44:24.375Z | listed |
| 610511015 | Wrathful Ego | 3100000 | 43 | 0 | 3599 | 2026-12-30T06:44:24.375Z | listed |
| 610511013 | Wrathful Mind | 2400000 | 10 | -16.859074399003696 | 3599 | 2026-12-30T06:44:24.375Z | listed |
| 610511014 | Wrathful Will | 3049799 | 7 | -1.6193870967741935 | 3599 | 2026-12-30T06:44:24.375Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610610013 | Odyle | ask\_drop\_watch | 200 | 52 |
| 610660030 | Fine Ruby Gemstone | ask\_rise\_watch | 5999 | 8 |
| 610511013 | Wrathful Mind | ask\_drop\_watch | 2400000 | 10 |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 82000 | 32 |
| 600590001 | Balaur's Essence | ask\_rise\_watch | 41000 | 8 |
| 610530011 | Raw Leather | ask\_drop\_watch | 10999 | 18 |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_rise\_watch | 299999 | 10 |
| 610660025 | Sapphire Gemstone | ask\_rise\_watch | 3700 | 20 |
| 610680054 | Pujery | thin\_listing\_risk | 7500 | 3 |
| 610620014 | Fine Orichalcum Ore | thin\_listing\_risk | 6444 | 4 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 65000000 | 3 |
| 610530001 | Refining Stone | thin\_listing\_risk | 1200 | 2 |

Showing up to 12 of 26 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
