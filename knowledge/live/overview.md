---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-30T00:44:23.242Z"
x-argyros-observed-at: "2026-12-29T23:44:23.242Z"
x-argyros-expired-after: "2026-12-30T02:44:23.242Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "7f55c8b8fec22f2c766b3cd8733cfee3796befc004722e097855a55b9b92c1ba"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "fdd8c77f1a21a63dae4d4103767e9bd34eaba82a56cd8c5db058ec16dbf49987"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "f8e9cbc6979fc5ba55ad19ff2d90e467efee3ab3075b239e13861b518ac63d62"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "c76df0253ceb8c56be8a53efd93633dae95ccb4333dcc5b3f6f1dba3312e6c78"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-30T00:29:09.527153873Z | 2026-12-30T01:29:09.527153873Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-29T23:44:23.242Z. Fetched UTC: 2026-12-30T00:29:10.03530912Z. Reference-only from 2026-12-30T00:44:23.242Z; no immediate purchase advice from 2026-12-30T02:44:23.242Z. Evaluate against the reader's current clock.

Rows: 93; listed: 74; listed at this observation: 74; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 962000 | 41 | 0 | 3597 | 2026-12-29T23:44:23.242Z | listed |
| 610511015 | Wrathful Ego | 3200000 | 37 | 0 | 3597 | 2026-12-29T23:44:23.242Z | listed |
| 610511013 | Wrathful Mind | 2800000 | 14 | 0 | 3597 | 2026-12-29T23:44:23.242Z | listed |
| 610511014 | Wrathful Will | 3049800 | 10 | -1.6193548387096774 | 3597 | 2026-12-29T23:44:23.242Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610530005 | Expert's Refining Stone | ask\_drop\_watch | 70000 | 14 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 65000000 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 999999 | 2 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 159999 | 4 |
| 610670044 | Calendula | thin\_listing\_risk | 4200 | 2 |
| 610680044 | Kukuru | thin\_listing\_risk | 100 | 1 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4400 | 1 |
| 610680053 | Conide | thin\_listing\_risk | 6000 | 3 |
| 610680054 | Pujery | thin\_listing\_risk | 4500 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 47500 | 3 |

Showing up to 12 of 17 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
