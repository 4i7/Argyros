---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-19T08:44:24.554Z"
x-argyros-observed-at: "2026-12-19T07:44:24.554Z"
x-argyros-expired-after: "2026-12-19T10:44:24.554Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2f9155d100879108af09c8cdb953c544c5ff26bfdcbc4107700a08255d21fbc6"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "931c9d40cfa7f1acef48eb1a590469a6d76f04ad4231ebe453a73ab9217981a4"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "faf2279905b1b6cb45b6cf255e3ea9a22a765d158950a4942963289f12114d72"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "eea127342e830f3abe8afecc31512ba4b6afe963cad2a05138c371ec6149d4b9"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-19T07:48:02.940375637Z | 2026-12-19T08:48:02.940375637Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-19T07:44:24.554Z. Fetched UTC: 2026-12-19T07:48:04.066526731Z. Reference-only from 2026-12-19T08:44:24.554Z; no immediate purchase advice from 2026-12-19T10:44:24.554Z. Evaluate against the reader's current clock.

Rows: 92; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 900000 | 54 | unknown | unknown | 2026-12-19T07:44:24.554Z | listed |
| 610511015 | Wrathful Ego | 3870000 | 58 | unknown | unknown | 2026-12-19T07:44:24.554Z | listed |
| 610511013 | Wrathful Mind | 3099999 | 46 | unknown | unknown | 2026-12-19T07:44:24.554Z | listed |
| 610511014 | Wrathful Will | 3400000 | 31 | unknown | unknown | 2026-12-19T07:44:24.554Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 522222 | 3 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 49799998 | 1 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 11000 | 2 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 160000 | 2 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 290000 | 4 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 15000 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 5900 | 1 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 220000 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 198777 | 1 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 53000 | 2 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 120000 | 3 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
