---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-17T20:44:26.853Z"
x-argyros-observed-at: "2026-12-17T19:44:26.853Z"
x-argyros-expired-after: "2026-12-17T22:44:26.853Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "f64bab5ef456e3ce91117f89d81565d9610c8970c8bbfd1b1d7228477af44765"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "4469714238d28d83f978745d99dbd2373cd87e150958e6fe4f62489692434a0f"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "31ee9b6afcb213b466fa86b5abfefecc6a589c9adbe901ec3e13764a1bf20794"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "1903b11c02ae7d880d7e296ccf2cfebe5b1e406af893bdecd48f8ed2c8c2c1e5"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-17T19:53:01.514389457Z | 2026-12-17T20:53:01.514389457Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-17T19:44:26.853Z. Fetched UTC: 2026-12-17T19:53:02.705256021Z. Reference-only from 2026-12-17T20:44:26.853Z; no immediate purchase advice from 2026-12-17T22:44:26.853Z. Evaluate against the reader's current clock.

Rows: 92; listed: 66; listed at this observation: 66; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 880000 | 41 | unknown | unknown | 2026-12-17T19:44:26.853Z | listed |
| 610511015 | Wrathful Ego | 4000000 | 26 | unknown | unknown | 2026-12-17T19:44:26.853Z | listed |
| 610511013 | Wrathful Mind | 3000000 | 50 | unknown | unknown | 2026-12-17T19:44:26.853Z | listed |
| 610511014 | Wrathful Will | 3599999 | 33 | unknown | unknown | 2026-12-17T19:44:26.853Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 78000000 | 2 |
| 610530005 | Expert's Refining Stone | thin\_listing\_risk | 53000 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 150000 | 4 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 3943 | 4 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 2650 | 3 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 6700 | 3 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 6333 | 2 |
| 610680049 | Morfa | thin\_listing\_risk | 5000 | 2 |
| 610680054 | Pujery | thin\_listing\_risk | 4500 | 3 |
| 610710001 | Orichalcum Ingot | thin\_listing\_risk | 8000 | 2 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 70000 | 3 |

Showing up to 12 of 16 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
