---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-13T00:44:25.544Z"
x-argyros-observed-at: "2026-12-12T23:44:25.544Z"
x-argyros-expired-after: "2026-12-13T02:44:25.544Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "823b81afde7ee3a7128ef19bc66c8edfe1a5671bc8edca94543ab750d05695be"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "c0eb5b2b0e6b2ca78a150d61dcdc932563016cc7c4f9810cac53926111cf7a5d"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "667717a41a8da8f2626cb0ebd49fd17fa3c09e43326b73070368a57ddd203c8f"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "2f015360323ebc8139e82ed91d0e6662769de9d2e9dd5ecca48451b7e2c8c411"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-13T00:02:24.20475748Z | 2026-12-13T01:02:24.20475748Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-12T23:44:25.544Z. Fetched UTC: 2026-12-13T00:02:25.836372547Z. Reference-only from 2026-12-13T00:44:25.544Z; no immediate purchase advice from 2026-12-13T02:44:25.544Z. Evaluate against the reader's current clock.

Rows: 87; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 925000 | 31 | unknown | unknown | 2026-12-12T23:44:25.544Z | listed |
| 610511015 | Wrathful Ego | 4749999 | 70 | unknown | unknown | 2026-12-12T23:44:25.544Z | listed |
| 610511013 | Wrathful Mind | 3600000 | 99 | unknown | unknown | 2026-12-12T23:44:25.544Z | listed |
| 610511014 | Wrathful Will | 3000000 | 67 | unknown | unknown | 2026-12-12T23:44:25.544Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 2900 | 2 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 7999 | 1 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 155000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 920000 | 2 |
| 610670043 | Azpha | thin\_listing\_risk | 5500 | 3 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 10000154 | 1 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 10000155 | 1 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 90000 | 1 |

Showing up to 12 of 18 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
