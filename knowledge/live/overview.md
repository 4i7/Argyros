---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-14T07:44:22.303Z"
x-argyros-observed-at: "2026-12-14T06:44:22.303Z"
x-argyros-expired-after: "2026-12-14T09:44:22.303Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "be15121b8fb76cd7d7ca67418e96d2d505e818d0dcd9242f0173b650b1488216"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "c1cd6af207e4bfdd37f691349749bf43aae22aedc69146bacd61c732a224b943"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "40df5641bea08f1746073495c98e3be9abad1d24ab15eaefa15585ef59d984d6"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "c2e73bb3929c0eb1c68ebed70c67a5fc1bb712a1ff9c412371d0ca5462b4bd44"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-14T07:02:58.908614283Z | 2026-12-14T08:02:58.908614283Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-14T06:44:22.303Z. Fetched UTC: 2026-12-14T07:03:00.268886802Z. Reference-only from 2026-12-14T07:44:22.303Z; no immediate purchase advice from 2026-12-14T09:44:22.303Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 950000 | 66 | -2.951103701342748 | 3599 | 2026-12-14T06:44:22.303Z | listed |
| 610511015 | Wrathful Ego | 4397990 | 65 | -0.00022737608003638017 | 3599 | 2026-12-14T06:44:22.303Z | listed |
| 610511013 | Wrathful Mind | 3900000 | 41 | 0 | 3599 | 2026-12-14T06:44:22.303Z | listed |
| 610511014 | Wrathful Will | 2888888 | 51 | 0.00024230835399588976 | 3599 | 2026-12-14T06:44:22.303Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610512002 | Soft Balaur Meat | ask\_rise\_watch | 29998 | 14 |
| 610530010 | Artisan's Ultimate Refining Stone | ask\_drop\_watch | 620000 | 45 |
| 610660027 | Ruby Gemstone | ask\_rise\_watch | 2666 | 17 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 144000 | 4 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 12000 | 4 |
| 610680049 | Morfa | thin\_listing\_risk | 2988 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 4444 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 30000 | 2 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 30000 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 55000 | 1 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
