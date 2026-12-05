---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-05T03:10:52.182Z"
x-argyros-observed-at: "2026-12-05T02:10:52.182Z"
x-argyros-expired-after: "2026-12-05T05:10:52.182Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2537f8ef2c00f251d5e0a763cb0b851bc59b91600bb658554289a4b939cf5e72"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "8b1b8f1affd4659c459aee5f925051dd6dcea2cf8de65bdc2eb634965b8dccc2"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "577915c6e2a83339d53682d1dae1281e5d3bdb5ecda23922e45687e76dae6baa"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "6a6e21ebf25837986ee7bc4587fbe069c172ccc9de74096837b535d91aa103e8"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-05T02:39:12.587678911Z | 2026-12-05T03:39:12.587678911Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-05T02:10:52.182Z. Fetched UTC: 2026-12-05T02:39:14.921927696Z. Reference-only from 2026-12-05T03:10:52.182Z; no immediate purchase advice from 2026-12-05T05:10:52.182Z. Evaluate against the reader's current clock.

Rows: 87; listed: 73; listed at this observation: 73; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 930000 | 28 | 6.896551724137931 | 3599 | 2026-12-05T02:10:52.182Z | listed |
| 610511015 | Wrathful Ego | 4900000 | 23 | 0.10214504596527069 | 3599 | 2026-12-05T02:10:52.182Z | listed |
| 610511013 | Wrathful Mind | 3988888 | 75 | -0.2778 | 3599 | 2026-12-05T02:10:52.182Z | listed |
| 610511014 | Wrathful Will | 3800000 | 39 | -2.3135493420689013 | 3599 | 2026-12-05T02:10:52.182Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620014 | Fine Orichalcum Ore | ask\_rise\_watch | 4999 | 11 |
| 610530011 | Raw Leather | ask\_rise\_watch | 10000 | 21 |
| 610512002 | Soft Balaur Meat | ask\_drop\_watch | 5500 | 21 |
| 610650018 | Radiant Asvata Log | ask\_drop\_watch | 790000 | 22 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 900000 | 10 |
| 610530014 | Spiritstone | thin\_listing\_risk | 776 | 1 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 2300 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650015 | Pure Yggdrasil Log | thin\_listing\_risk | 500 | 2 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5500 | 3 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 999999 | 3 |

Showing up to 12 of 30 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
