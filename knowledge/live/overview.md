---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-14T00:44:23.28Z"
x-argyros-observed-at: "2026-12-13T23:44:23.28Z"
x-argyros-expired-after: "2026-12-14T02:44:23.28Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "5ee6d9351f2a04234bb2af9bff2c74123b87efd6413286ff33c7126f100f42df"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "7d191c7ac329142f969a9a6ea5aca020a74e7146b06eb6ed8f3a216ac283daa7"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "e9fdeb0532b14ab4721083e2b93ab2886c8b246433b12ea945e1196d5873f3ac"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "03c5c3351a746c30c22ef1dd38cfa4a77ed4a13be28e6eaa368fff1f5fe7579a"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-14T00:02:16.949303578Z | 2026-12-14T01:02:16.949303578Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-13T23:44:23.28Z. Fetched UTC: 2026-12-14T00:02:17.987663697Z. Reference-only from 2026-12-14T00:44:23.28Z; no immediate purchase advice from 2026-12-14T02:44:23.28Z. Evaluate against the reader's current clock.

Rows: 87; listed: 72; listed at this observation: 72; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 999999 | 25 | 0 | 3596 | 2026-12-13T23:44:23.28Z | listed |
| 610511015 | Wrathful Ego | 4555555 | 66 | -4.428902717329051 | 3596 | 2026-12-13T23:44:23.28Z | listed |
| 610511013 | Wrathful Mind | 3900000 | 72 | -1.0146003464488988 | 3596 | 2026-12-13T23:44:23.28Z | listed |
| 610511014 | Wrathful Will | 3199999 | 50 | -0.00003125 | 3596 | 2026-12-13T23:44:23.28Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610670048 | Fresh Calendula | ask\_drop\_watch | 6650 | 8 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 299999 | 6 |
| 610660034 | Radiant Sapphire Gemstone | ask\_rise\_watch | 1249999 | 6 |
| 610610014 | Fine Odyle | ask\_rise\_watch | 11898 | 57 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 9997 | 3 |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 21888 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 144444 | 3 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1149999 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4444 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 2 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
