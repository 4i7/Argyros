---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T20:44:23.875Z"
x-argyros-observed-at: "2026-12-19T19:44:23.875Z"
x-argyros-expired-after: "2026-12-19T22:44:23.875Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "0e1c873177892c45a65b04b3b17594a46fc5c47dc8d921bba9e4553d34170a89"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "0737f8a11d17e73d130f4810b5bb263c11fd91036b4fb60c5a1f8f0fcaf2ec0f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "27b92678204478637f2cb7aea44ce28642f5c349b24fc65ec142b61962e3e5f4"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "d1fae7711ba5bd8eede116d7ff606b22f64d18b1237a3427e29f99599f1ee744"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T20:40:57.810608669Z | 2026-12-19T21:40:57.810608669Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T19:44:23.875Z. Fetched UTC: 2026-12-19T20:40:59.231198898Z. Reference-only from 2026-12-19T20:44:23.875Z; no immediate purchase advice from 2026-12-19T22:44:23.875Z. Evaluate against the reader's current clock.

Rows: 92; listed: 62; listed at this observation: 62; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1000000 | 27 | -9.9999909999991 | 3598 | 2026-12-19T19:44:23.875Z | listed |
| 610511015 | Wrathful Ego | 3650000 | 69 | -0.8152173913043478 | 3598 | 2026-12-19T19:44:23.875Z | listed |
| 610511013 | Wrathful Mind | 2890000 | 48 | -0.3448275862068966 | 3598 | 2026-12-19T19:44:23.875Z | listed |
| 610511014 | Wrathful Will | 3499998 | 8 | 11.11104761904762 | 3598 | 2026-12-19T19:44:23.875Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460006 | Sealed Dark Veil Wings | ask\_rise\_watch | 888888 | 14 |
| 610610013 | Odyle | ask\_rise\_watch | 5800 | 45 |
| 610511014 | Wrathful Will | ask\_rise\_watch | 3499998 | 8 |
| 610610016 | Radiant Odyle | ask\_drop\_watch | 1000000 | 27 |
| 516530001 | Amplify Stone (Unique) | ask\_drop\_watch | 235555 | 50 |
| 610660025 | Sapphire Gemstone | thin\_listing\_risk | 8500 | 2 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1290000 | 2 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 848000 | 3 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7440 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 2299 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 230000 | 3 |

Showing up to 12 of 28 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
