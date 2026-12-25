---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-25T08:44:21.177Z"
x-argyros-observed-at: "2026-12-25T07:44:21.177Z"
x-argyros-expired-after: "2026-12-25T10:44:21.177Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "296c7e1f4ed0db47ee17cf76b91f74924d8d822e97ad2a95d82d0cf222280b92"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "fc1c92eefd231a93e3155526341cc9dbde9880b2ebd1f82aaa1e915af3a3cad0"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "399766b877dd26f2ce1ca47fde73d98e7430dc09009f06a2aefa9e2fb4465523"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "44740e7a1dafe2bdca8114f1fdb3059c661690b9b86f37530f025c42a84ee2f0"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-25T08:02:39.452859882Z | 2026-12-25T09:02:39.452859882Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-25T07:44:21.177Z. Fetched UTC: 2026-12-25T08:02:40.666040825Z. Reference-only from 2026-12-25T08:44:21.177Z; no immediate purchase advice from 2026-12-25T10:44:21.177Z. Evaluate against the reader's current clock.

Rows: 93; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1100000 | 17 | 0.9174311926605505 | 3595 | 2026-12-25T07:44:21.177Z | listed |
| 610511015 | Wrathful Ego | 3000000 | 56 | 9.090909090909092 | 3595 | 2026-12-25T07:44:21.177Z | listed |
| 610511013 | Wrathful Mind | 2450000 | 45 | 22.5 | 3595 | 2026-12-25T07:44:21.177Z | listed |
| 610511014 | Wrathful Will | 2777775 | 39 | 15.740625 | 3595 | 2026-12-25T07:44:21.177Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 298000 | 17 |
| 610511013 | Wrathful Mind | ask\_rise\_watch | 2450000 | 45 |
| 610660031 | Pure Sapphire Gemstone | ask\_rise\_watch | 216999 | 16 |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 53800 | 26 |
| 610620014 | Fine Orichalcum Ore | ask\_rise\_watch | 7000 | 37 |
| 610511014 | Wrathful Will | ask\_rise\_watch | 2777775 | 39 |
| 610530008 | Artisan's Refining Stone | ask\_drop\_watch | 490000 | 7 |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 235000 | 49 |
| 610511015 | Wrathful Ego | ask\_rise\_watch | 3000000 | 56 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1780 | 1 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1050000 | 2 |
| 610512002 | Soft Balaur Meat | thin\_listing\_risk | 20000 | 4 |

Showing up to 12 of 31 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
