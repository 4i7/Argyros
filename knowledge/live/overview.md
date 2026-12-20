---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T08:44:22.906Z"
x-argyros-observed-at: "2026-12-20T07:44:22.906Z"
x-argyros-expired-after: "2026-12-20T10:44:22.906Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "f8f8398639bc8990c0f054f8ee8ac044d6da6e0d312222da1ed9ab7e10bc065d"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "e9d0ad4dd4929c229ba18e989b892f62749e0af7b24ddb58b1218baf8d34ed6f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "6e5b7762e9b1c8a7f46759d3fec5ba3ab4a924e7c99f18c8eddf07147744f45a"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "362b331135d21bdbbe9303bab3aeadfd0312ae4379f6316de90d6ce54dc15c20"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T08:28:14.785144053Z | 2026-12-20T09:28:14.785144053Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T07:44:22.906Z. Fetched UTC: 2026-12-20T08:28:15.747399711Z. Reference-only from 2026-12-20T08:44:22.906Z; no immediate purchase advice from 2026-12-20T10:44:22.906Z. Evaluate against the reader's current clock.

Rows: 92; listed: 63; listed at this observation: 63; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 988000 | 66 | 1.8556701030927836 | 3598 | 2026-12-20T07:44:22.906Z | listed |
| 610511015 | Wrathful Ego | 3600000 | 59 | 0 | 3598 | 2026-12-20T07:44:22.906Z | listed |
| 610511013 | Wrathful Mind | 3200000 | 26 | 14.285714285714286 | 3598 | 2026-12-20T07:44:22.906Z | listed |
| 610511014 | Wrathful Will | 3099999 | 8 | -0.000032258064516129034 | 3598 | 2026-12-20T07:44:22.906Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610660032 | Pure Diamond Gemstone | ask\_drop\_watch | 189990 | 9 |
| 610530014 | Spiritstone | ask\_drop\_watch | 2499 | 12 |
| 516530001 | Amplify Stone (Unique) | ask\_rise\_watch | 228888 | 57 |
| 610511013 | Wrathful Mind | ask\_rise\_watch | 3200000 | 26 |
| 600590001 | Balaur's Essence | ask\_rise\_watch | 41110 | 7 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7777 | 3 |
| 610740012 | Asvata Paper | thin\_listing\_risk | 5000 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 77777 | 3 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1289999 | 3 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 840000 | 4 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
