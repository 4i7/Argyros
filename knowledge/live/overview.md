---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T13:44:23.532Z"
x-argyros-observed-at: "2026-12-19T12:44:23.532Z"
x-argyros-expired-after: "2026-12-19T15:44:23.532Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "7b10c6dbbc03d03834dc4fde716bd961c310ec7d4bdf7e25fd63ffad744679be"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "cf58a75931d5c23c30e56501f0129a283b5328f07561274cfb51199ba063df66"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "f2d678534cbf7094906e5fb0ae4a59fac6ca7c3001406a63f671c15f6a0da02b"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "d8306041878def252c78a914ee35ea8dcaec9d18b22eb92f9da14b277bcd3ed7"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T13:39:09.780140692Z | 2026-12-19T14:39:09.780140692Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T12:44:23.532Z. Fetched UTC: 2026-12-19T13:39:11.453066288Z. Reference-only from 2026-12-19T13:44:23.532Z; no immediate purchase advice from 2026-12-19T15:44:23.532Z. Evaluate against the reader's current clock.

Rows: 92; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 25 | 1.1235955056179776 | 3598 | 2026-12-19T12:44:23.532Z | listed |
| 610511015 | Wrathful Ego | 3844444 | 55 | -0.1443116883116883 | 3598 | 2026-12-19T12:44:23.532Z | listed |
| 610511013 | Wrathful Mind | 3050000 | 47 | -1.6129032258064515 | 3598 | 2026-12-19T12:44:23.532Z | listed |
| 610511014 | Wrathful Will | 3155555 | 21 | -7.189558823529412 | 3598 | 2026-12-19T12:44:23.532Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530008 | Artisan's Refining Stone | ask\_drop\_watch | 410000 | 6 |
| 600590001 | Balaur's Essence | ask\_rise\_watch | 41111 | 7 |
| 610650016 | Pure Asvata Log | ask\_rise\_watch | 222999 | 6 |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 180000 | 16 |
| 610660030 | Fine Ruby Gemstone | ask\_drop\_watch | 6500 | 5 |
| 610730025 | Enhanced Robust Balaur Scale | ask\_drop\_watch | 165555 | 9 |
| 516530001 | Amplify Stone (Unique) | ask\_drop\_watch | 249999 | 31 |
| 610530014 | Spiritstone | ask\_rise\_watch | 2200 | 7 |
| 610610014 | Fine Odyle | ask\_rise\_watch | 10800 | 48 |
| 610650012 | Asvata Log | thin\_listing\_risk | 8111 | 4 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 960000 | 3 |
| 610530011 | Raw Leather | thin\_listing\_risk | 6899 | 3 |

Showing up to 12 of 32 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
