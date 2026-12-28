---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-28T10:44:24.36Z"
x-argyros-observed-at: "2026-12-28T09:44:24.36Z"
x-argyros-expired-after: "2026-12-28T12:44:24.36Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "836a12473f322003022a6f731ac70952fd7c1e455892d635c3f1429c0d294df1"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "20b198bcb6f991f1a606818b496dc20ac3a7e2591ad4e95e1d3bf6c3a01da913"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "6554f7a40abab3bdbed4e03e994a44d2c074257e4704593b41b4665d73d286c2"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "87ee21b3d5660eecc9e80c95b94e06c59706c84d204a2c101b2741f4ed2695fc"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-28T10:28:52.823577878Z | 2026-12-28T11:28:52.823577878Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-28T09:44:24.36Z. Fetched UTC: 2026-12-28T10:28:53.800015136Z. Reference-only from 2026-12-28T10:44:24.36Z; no immediate purchase advice from 2026-12-28T12:44:24.36Z. Evaluate against the reader's current clock.

Rows: 93; listed: 76; listed at this observation: 76; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 46 | -5 | 3599 | 2026-12-28T09:44:24.36Z | listed |
| 610511015 | Wrathful Ego | 2749997 | 10 | 0 | 3599 | 2026-12-28T09:44:24.36Z | listed |
| 610511013 | Wrathful Mind | 2199998 | 20 | -0.0000909090909090909 | 3599 | 2026-12-28T09:44:24.36Z | listed |
| 610511014 | Wrathful Will | 2799997 | 20 | -0.00010714285714285714 | 3599 | 2026-12-28T09:44:24.36Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 400000 | 28 |
| 610530014 | Spiritstone | ask\_rise\_watch | 2955 | 8 |
| 610530005 | Expert's Refining Stone | ask\_rise\_watch | 65000 | 10 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 660000 | 45 |
| 610710001 | Orichalcum Ingot | ask\_drop\_watch | 8500 | 22 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 554000 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 97999999 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 185997 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 4250 | 1 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 2900 | 2 |

Showing up to 12 of 22 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
