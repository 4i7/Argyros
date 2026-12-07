---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-07T13:44:24.742Z"
x-argyros-observed-at: "2026-12-07T12:44:24.742Z"
x-argyros-expired-after: "2026-12-07T15:44:24.742Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "8c8d2556110dd6182bc3aa912af0ecca6063a8ba0617b580ea64223b865f10b0"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "20e130afc130da15ba7774da01b8b6c4d02542172a2140e43dc75800a16aa37d"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "cfa5b6f2d06f5ceb1ee6b95ee11943ffde0ad654f5e233f8722d004bf69e1385"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "9384143f508870a3dafe9d70005e38444181d81501bd7cd506b746a28d0a2444"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-07T13:27:16.432877327Z | 2026-12-07T14:27:16.432877327Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-07T12:44:24.742Z. Fetched UTC: 2026-12-07T13:27:17.658151766Z. Reference-only from 2026-12-07T13:44:24.742Z; no immediate purchase advice from 2026-12-07T15:44:24.742Z. Evaluate against the reader's current clock.

Rows: 87; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 880000 | 100 | -1.1121511815412346 | 3599 | 2026-12-07T12:44:24.742Z | listed |
| 610511015 | Wrathful Ego | 4999999 | 8 | -0.00002 | 3599 | 2026-12-07T12:44:24.742Z | listed |
| 610511013 | Wrathful Mind | 4200000 | 30 | -4.502046384720328 | 3599 | 2026-12-07T12:44:24.742Z | listed |
| 610511014 | Wrathful Will | 3150000 | 71 | 0 | 3599 | 2026-12-07T12:44:24.742Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610710001 | Orichalcum Ingot | ask\_drop\_watch | 3000 | 14 |
| 610710006 | Fine Thick Balaur Horn | ask\_drop\_watch | 20000 | 7 |
| 610512002 | Soft Balaur Meat | ask\_rise\_watch | 9000 | 5 |
| 610620014 | Fine Orichalcum Ore | ask\_drop\_watch | 3700 | 20 |
| 602460002 | Sealed Blue Wave Wings | ask\_drop\_watch | 250000 | 33 |
| 610660027 | Ruby Gemstone | ask\_rise\_watch | 2900 | 6 |
| 610530008 | Artisan's Refining Stone | ask\_drop\_watch | 228888 | 13 |
| 610660032 | Pure Diamond Gemstone | ask\_drop\_watch | 150000 | 17 |
| 610680053 | Conide | ask\_rise\_watch | 4543 | 9 |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 159999 | 54 |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 40000 | 12 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 150000 | 14 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
