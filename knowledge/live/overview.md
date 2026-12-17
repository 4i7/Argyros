---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-17T23:44:24.101Z"
x-argyros-observed-at: "2026-12-17T22:44:24.101Z"
x-argyros-expired-after: "2026-12-18T01:44:24.101Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "943bff7079f7d6b85154b948875276fc648c72e0ad417773a56fc7a2ca2d9255"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "7bdff7d5034fdca50f2e133153795c55448c38f0bfb90f8695ac78e662ac7650"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "63e8b6bce99593125999e08435b6385a667a0e9dd9435ee4a7f562d14f86430d"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "1475e49813409fb70b1bded7f0763766ac8359835c1140c74412632c34e3f7f2"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-17T23:02:28.46214344Z | 2026-12-18T00:02:28.46214344Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-17T22:44:24.101Z. Fetched UTC: 2026-12-17T23:02:29.987648404Z. Reference-only from 2026-12-17T23:44:24.101Z; no immediate purchase advice from 2026-12-18T01:44:24.101Z. Evaluate against the reader's current clock.

Rows: 92; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 30 | 9.523809523809524 | 3600 | 2026-12-17T22:44:24.101Z | listed |
| 610511015 | Wrathful Ego | 4200000 | 21 | 0 | 3600 | 2026-12-17T22:44:24.101Z | listed |
| 610511013 | Wrathful Mind | 3400000 | 45 | 3.0303030303030303 | 3600 | 2026-12-17T22:44:24.101Z | listed |
| 610511014 | Wrathful Will | 3650000 | 29 | 10.606060606060606 | 3600 | 2026-12-17T22:44:24.101Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650014 | Fine Asvata Log | ask\_drop\_watch | 12000 | 12 |
| 610660031 | Pure Sapphire Gemstone | ask\_rise\_watch | 219500 | 7 |
| 610620014 | Fine Orichalcum Ore | ask\_rise\_watch | 12800 | 7 |
| 610660032 | Pure Diamond Gemstone | ask\_drop\_watch | 125000 | 7 |
| 610511014 | Wrathful Will | ask\_rise\_watch | 3650000 | 29 |
| 610610016 | Radiant Odyle | ask\_rise\_watch | 920000 | 30 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 20000000 | 2 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 4500 | 1 |
| 610650012 | Asvata Log | thin\_listing\_risk | 8000 | 4 |
| 610610015 | Pure Odyle | thin\_listing\_risk | 158000 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 6333 | 2 |
| 610680051 | Raydam | thin\_listing\_risk | 4599 | 2 |

Showing up to 12 of 25 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
