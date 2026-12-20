---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-20T10:44:24.813Z"
x-argyros-observed-at: "2026-12-20T09:44:24.813Z"
x-argyros-expired-after: "2026-12-20T12:44:24.813Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "3139c769c91ed8a8fe77707b2379def9558382e5e44b45b11ec8cde96bd2dbef"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "9540eea9cf735c3e179500c9c39f02c571e7bb98fd408006095639c2235603eb"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "d67e1308029350d041ce566a85d17003329d37286bd0e45b8ea345e5caedacfe"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "e5d7c0bb9381bc70b9813d3d79f9e5f9f94950ecfba6d3d9169c6079726ec740"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-20T10:02:29.305567876Z | 2026-12-20T11:02:29.305567876Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-20T09:44:24.813Z. Fetched UTC: 2026-12-20T10:02:30.246344892Z. Reference-only from 2026-12-20T10:44:24.813Z; no immediate purchase advice from 2026-12-20T12:44:24.813Z. Evaluate against the reader's current clock.

Rows: 92; listed: 65; listed at this observation: 65; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 979997 | 77 | -0.8100202429149798 | 3599 | 2026-12-20T09:44:24.813Z | listed |
| 610511015 | Wrathful Ego | 3450000 | 64 | -6.756756756756757 | 3599 | 2026-12-20T09:44:24.813Z | listed |
| 610511013 | Wrathful Mind | 3098999 | 27 | 0 | 3599 | 2026-12-20T09:44:24.813Z | listed |
| 610511014 | Wrathful Will | 3349999 | 12 | -0.000029850746268656717 | 3599 | 2026-12-20T09:44:24.813Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | ask\_rise\_watch | 41108 | 6 |
| 610650014 | Fine Asvata Log | ask\_rise\_watch | 13999 | 18 |
| 610660033 | Pure Ruby Gemstone | ask\_drop\_watch | 166666 | 10 |
| 602460005 | Sealed Kromede Wings | ask\_rise\_watch | 599980 | 10 |
| 610530008 | Artisan's Refining Stone | ask\_rise\_watch | 477776 | 6 |
| 610610013 | Odyle | ask\_rise\_watch | 5200 | 55 |
| 610680054 | Pujery | thin\_listing\_risk | 5900 | 1 |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 1289999 | 3 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 848000 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 15000 | 1 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
