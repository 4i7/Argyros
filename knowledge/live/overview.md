---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-22T23:44:24.705Z"
x-argyros-observed-at: "2026-12-22T22:44:24.705Z"
x-argyros-expired-after: "2026-12-23T01:44:24.705Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "a787e3c0199fd06c411b1189c4a6ca19733aae87870ef9c128278575175a6dab"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "ec2a4a72435597c8962fe45f04e0dc7e687697ac24d810bb3d9738e69fb673c9"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "092d5146e750f3930966c81a0e82be63e1256dad3219fa7cb254781eef2d5c96"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "4e9701560a46540806b17e1f6c3df0273be224d55500a101b00b7cd1c414cbb0"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-22T23:22:30.972742254Z | 2026-12-23T00:22:30.972742254Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-22T22:44:24.705Z. Fetched UTC: 2026-12-22T23:22:32.174226403Z. Reference-only from 2026-12-22T23:44:24.705Z; no immediate purchase advice from 2026-12-23T01:44:24.705Z. Evaluate against the reader's current clock.

Rows: 93; listed: 75; listed at this observation: 75; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 95; accepted: 93; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 850000 | 57 | 0 | 3598 | 2026-12-22T22:44:24.705Z | listed |
| 610511015 | Wrathful Ego | 2999999 | 54 | -2.8777022669646812 | 3598 | 2026-12-22T22:44:24.705Z | listed |
| 610511013 | Wrathful Mind | 2777777 | 28 | -0.7936785714285715 | 3598 | 2026-12-22T22:44:24.705Z | listed |
| 610511014 | Wrathful Will | 2900000 | 57 | 0 | 3598 | 2026-12-22T22:44:24.705Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610610013 | Odyle | ask\_rise\_watch | 5400 | 35 |
| 610530011 | Raw Leather | ask\_drop\_watch | 4000 | 20 |
| 610620013 | Orichalcum Ore | ask\_rise\_watch | 3800 | 13 |
| 610720011 | Strong Leather | ask\_drop\_watch | 16000 | 9 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 71500000 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 4 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 976 | 2 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 3 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15999 | 2 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680047 | Inina | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 2500 | 1 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
