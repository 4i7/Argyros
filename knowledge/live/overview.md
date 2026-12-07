---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-07T18:44:23.17Z"
x-argyros-observed-at: "2026-12-07T17:44:23.17Z"
x-argyros-expired-after: "2026-12-07T20:44:23.17Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2595cdf59763ceef2c73935c667b0d6ab8022226a855c2b3234ffa2f2400756e"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "cb7c83029942a837435cb8be4a8004d961485b41209b05c414a795fde8ee11a7"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "73669fd52ccbd2446cf3c8981de35b19dde0d61bc3e8a4376d63946e99330c60"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "442c4cd4638e171234ac05d91bf3e489373a688937719795d566692d509f583e"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-07T18:10:32.831396683Z | 2026-12-07T19:10:32.831396683Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-07T17:44:23.17Z. Fetched UTC: 2026-12-07T18:10:34.490308741Z. Reference-only from 2026-12-07T18:44:23.17Z; no immediate purchase advice from 2026-12-07T20:44:23.17Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 888886 | 41 | -0.9043498424745652 | 3599 | 2026-12-07T17:44:23.17Z | listed |
| 610511015 | Wrathful Ego | 4999990 | 14 | 0 | 3599 | 2026-12-07T17:44:23.17Z | listed |
| 610511013 | Wrathful Mind | 4394980 | 7 | -2.3120693487441653 | 3599 | 2026-12-07T17:44:23.17Z | listed |
| 610511014 | Wrathful Will | 3349999 | 41 | 3.715139318885449 | 3599 | 2026-12-07T17:44:23.17Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610730011 | Asvata Wood | ask\_rise\_watch | 30000 | 5 |
| 610660029 | Fine Diamond Gemstone | ask\_rise\_watch | 9488 | 15 |
| 610710006 | Fine Thick Balaur Horn | ask\_drop\_watch | 9500 | 12 |
| 610660032 | Pure Diamond Gemstone | ask\_drop\_watch | 120000 | 27 |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 35000 | 15 |
| 610620016 | Radiant Orichalcum Ore | ask\_drop\_watch | 850000 | 16 |
| 610620015 | Pure Orichalcum Ore | ask\_drop\_watch | 200000 | 24 |
| 610730022 | Enhanced Thick Balaur Scale | ask\_drop\_watch | 40000 | 7 |
| 610680050 | Ohkra | thin\_listing\_risk | 5999 | 3 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 350000 | 1 |
| 610530014 | Spiritstone | thin\_listing\_risk | 888 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 355555 | 1 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
