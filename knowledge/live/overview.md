---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-18T15:44:22.962Z"
x-argyros-observed-at: "2026-12-18T14:44:22.962Z"
x-argyros-expired-after: "2026-12-18T17:44:22.962Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "7a79dd750360bc0b8ac20a14eccb20421fa12c338a682767abc0c62c49fdc928"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "9a134baa8c429727288f122e0e36d0a8cda33da27708321049c20f5b0831e795"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "061693a32a191ea3002214fb1be92d36c76217a12e219c7e6c3c8fb7b423c63f"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "30ec0f837ddb0fe02c0a7f12a1e71571704cf760cb0ad4d4ae90fed70261ca8d"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-18T15:18:09.437755962Z | 2026-12-18T16:18:09.437755962Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-18T14:44:22.962Z. Fetched UTC: 2026-12-18T15:18:11.084980364Z. Reference-only from 2026-12-18T15:44:22.962Z; no immediate purchase advice from 2026-12-18T17:44:22.962Z. Evaluate against the reader's current clock.

Rows: 92; listed: 63; listed at this observation: 63; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 935000 | 25 | 3.888888888888889 | 3598 | 2026-12-18T14:44:22.962Z | listed |
| 610511015 | Wrathful Ego | 3800000 | 48 | -2.5641025641025643 | 3598 | 2026-12-18T14:44:22.962Z | listed |
| 610511013 | Wrathful Mind | 3055555 | 53 | -2.065513482536373 | 3598 | 2026-12-18T14:44:22.962Z | listed |
| 610511014 | Wrathful Will | 3500000 | 39 | -5.405405405405405 | 3598 | 2026-12-18T14:44:22.962Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620014 | Fine Orichalcum Ore | ask\_rise\_watch | 12500 | 12 |
| 610650014 | Fine Asvata Log | ask\_drop\_watch | 11000 | 11 |
| 610650012 | Asvata Log | ask\_drop\_watch | 6000 | 6 |
| 610610015 | Pure Odyle | ask\_rise\_watch | 175000 | 46 |
| 610720011 | Strong Leather | ask\_drop\_watch | 15000 | 8 |
| 516520001 | Amplify Stone (Heroic) | ask\_rise\_watch | 575000 | 26 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 165000 | 4 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 4000 | 3 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 977700 | 4 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 599000 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49800000 | 2 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 5000 | 3 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
