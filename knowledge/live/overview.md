---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T23:44:23.189Z"
x-argyros-observed-at: "2026-12-19T22:44:23.189Z"
x-argyros-expired-after: "2026-12-20T01:44:23.189Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "ecf81b9dbf7c29da3323b1a0ad7853a5865648ab34640cb262887b89cd66b811"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "c51a85c7e6b5d9710742266848850d5f65b6e75d148e6232f85150ec10b337b6"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "364c0b3df0ff211c3b1afa74134c80e4fc1e027123107b3d3f016726a3d8dfc5"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "21fb21952bd38010793eda3f08545e26489c8fba9d71941685ec293515e0c408"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T23:32:06.267335837Z | 2026-12-20T00:32:06.267335837Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T22:44:23.189Z. Fetched UTC: 2026-12-19T23:32:06.941019483Z. Reference-only from 2026-12-19T23:44:23.189Z; no immediate purchase advice from 2026-12-20T01:44:23.189Z. Evaluate against the reader's current clock.

Rows: 92; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 999999 | 36 | 5.263052631578947 | 3598 | 2026-12-19T22:44:23.189Z | listed |
| 610511015 | Wrathful Ego | 3720000 | 63 | 0.000053763469765306326 | 3598 | 2026-12-19T22:44:23.189Z | listed |
| 610511013 | Wrathful Mind | 2899999 | 43 | 0.34598615916955017 | 3598 | 2026-12-19T22:44:23.189Z | listed |
| 610511014 | Wrathful Will | 3499997 | 14 | 0 | 3598 | 2026-12-19T22:44:23.189Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 477776 | 6 |
| 610660034 | Radiant Sapphire Gemstone | ask\_rise\_watch | 1000000 | 23 |
| 602460006 | Sealed Dark Veil Wings | ask\_drop\_watch | 800000 | 16 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 235000 | 3 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 5500 | 3 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1290000 | 1 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 848000 | 4 |
| 610530011 | Raw Leather | thin\_listing\_risk | 7440 | 3 |
| 610530014 | Spiritstone | thin\_listing\_risk | 2299 | 4 |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 2798 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 3500 | 3 |

Showing up to 12 of 29 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
