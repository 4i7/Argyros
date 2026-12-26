---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-26T22:44:24.233Z"
x-argyros-observed-at: "2026-12-26T21:44:24.233Z"
x-argyros-expired-after: "2026-12-27T00:44:24.233Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "62a112d966a958dbbfca021053adc4a3a941e2c19ac6db14c43be94c21d85435"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "5853af29efc7d4cd3312d544e6d3b5976e0fa10eee8748e5f068399e95d27736"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "9a2512bd7be217d81da8e2a6df623736b62801714385b8d299d71da1efc06eee"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "bfda0311f1af12364bbd7ee05f22df3bd8dde4d55b49f4637496c9874214963a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-26T22:24:03.011689136Z | 2026-12-26T23:24:03.011689136Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-26T21:44:24.233Z. Fetched UTC: 2026-12-26T22:24:04.161630165Z. Reference-only from 2026-12-26T22:44:24.233Z; no immediate purchase advice from 2026-12-27T00:44:24.233Z. Evaluate against the reader's current clock.

Rows: 93; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 990000 | 38 | -9.999181810743734 | 3600 | 2026-12-26T21:44:24.233Z | listed |
| 610511015 | Wrathful Ego | 2500000 | 60 | -1.768172888015717 | 3600 | 2026-12-26T21:44:24.233Z | listed |
| 610511013 | Wrathful Mind | 1750000 | 55 | -5.40530314086826 | 3600 | 2026-12-26T21:44:24.233Z | listed |
| 610511014 | Wrathful Will | 2444444 | 27 | 6.280173913043479 | 3600 | 2026-12-26T21:44:24.233Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610620015 | Pure Orichalcum Ore | ask\_rise\_watch | 260000 | 15 |
| 610530011 | Raw Leather | ask\_drop\_watch | 10900 | 13 |
| 610660036 | Radiant Ruby Gemstone | ask\_drop\_watch | 1050000 | 8 |
| 610660034 | Radiant Sapphire Gemstone | ask\_drop\_watch | 1000000 | 31 |
| 610530001 | Refining Stone | ask\_drop\_watch | 750 | 15 |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_rise\_watch | 170000 | 19 |
| 610730011 | Asvata Wood | ask\_drop\_watch | 15000 | 6 |
| 610610016 | Radiant Odyle | ask\_drop\_watch | 990000 | 38 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 990000 | 26 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 650000 | 8 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 480000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1300000 | 3 |

Showing up to 12 of 34 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
