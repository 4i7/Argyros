---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-12T11:44:24.977Z"
x-argyros-observed-at: "2026-12-12T10:44:24.977Z"
x-argyros-expired-after: "2026-12-12T13:44:24.977Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "f8de1232ba446da5c2cd0cba02e7ec4c970b5317b427867c3765f1a59ed8e248"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "8c2def0cf82198e34a88478669402a9ed38d4a7fb5635c225df5fd335edc51e5"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "f703dce431a313f5be8b00484a1bf0f3f47775975fd3ccc2202f17f67e9abe0a"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "3e464f4a9f7e658bb0652ec73e6da3375579f7ef1841980a8d3774ac2ae34f48"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-12T11:02:23.489613875Z | 2026-12-12T12:02:23.489613875Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-12T10:44:24.977Z. Fetched UTC: 2026-12-12T11:02:24.584405741Z. Reference-only from 2026-12-12T11:44:24.977Z; no immediate purchase advice from 2026-12-12T13:44:24.977Z. Evaluate against the reader's current clock.

Rows: 87; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 906666 | 37 | unknown | unknown | 2026-12-12T10:44:24.977Z | listed |
| 610511015 | Wrathful Ego | 4800000 | 59 | unknown | unknown | 2026-12-12T10:44:24.977Z | listed |
| 610511013 | Wrathful Mind | 4250000 | 62 | unknown | unknown | 2026-12-12T10:44:24.977Z | listed |
| 610511014 | Wrathful Will | 3333332 | 67 | unknown | unknown | 2026-12-12T10:44:24.977Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 998888 | 2 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 1300 | 4 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 7999 | 2 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 989000 | 4 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 2 |
| 610680050 | Ohkra | thin\_listing\_risk | 5498 | 3 |
| 610680051 | Raydam | thin\_listing\_risk | 5500 | 3 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 69876 | 3 |
| 610730020 | Diamond Decoration | thin\_listing\_risk | 7500 | 1 |

Showing up to 12 of 14 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
