---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T20:44:23.168Z"
x-argyros-observed-at: "2026-12-20T19:44:23.168Z"
x-argyros-expired-after: "2026-12-20T22:44:23.168Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "51585c8c1f815ac8ec05bd8a5c395c8d74cc0578493dc4e23eae1091a136d507"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "116585f567d34f2c17fb957f4572dfe50f87364d54d6b61a998e923833fe597a"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "e59ddd06b2b2efdb0cc87378b4e0d9338972b79e96aa33cde29569a444942f6d"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "aca9215eb0bf242127d9865740704c24e547d8dd05208b4df3905f9ec2a18869"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T20:02:19.555221413Z | 2026-12-20T21:02:19.555221413Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T19:44:23.168Z. Fetched UTC: 2026-12-20T20:02:20.714072838Z. Reference-only from 2026-12-20T20:44:23.168Z; no immediate purchase advice from 2026-12-20T22:44:23.168Z. Evaluate against the reader's current clock.

Rows: 92; listed: 63; listed at this observation: 63; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 925000 | 62 | -2.6315789473684212 | 3598 | 2026-12-20T19:44:23.168Z | listed |
| 610511015 | Wrathful Ego | 3299990 | 51 | 0 | 3598 | 2026-12-20T19:44:23.168Z | listed |
| 610511013 | Wrathful Mind | 2900000 | 41 | 0 | 3598 | 2026-12-20T19:44:23.168Z | listed |
| 610511014 | Wrathful Will | 3149966 | 38 | 0 | 3598 | 2026-12-20T19:44:23.168Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_rise\_watch | 288000 | 10 |
| 610650012 | Asvata Log | ask\_rise\_watch | 7000 | 7 |
| 610660025 | Sapphire Gemstone | ask\_rise\_watch | 6900 | 18 |
| 602460005 | Sealed Kromede Wings | ask\_drop\_watch | 450000 | 11 |
| 602460006 | Sealed Dark Veil Wings | ask\_drop\_watch | 800000 | 12 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 10000 | 1 |
| 610530011 | Raw Leather | thin\_listing\_risk | 8885 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 199999 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 5200 | 4 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 16000 | 1 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
