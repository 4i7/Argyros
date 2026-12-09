---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-09T12:44:26.731Z"
x-argyros-observed-at: "2026-12-09T11:44:26.731Z"
x-argyros-expired-after: "2026-12-09T14:44:26.731Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "93d0b7b165c24fb89919c3aa979f6f6764b438af4504f2a5763fed0e48f13b41"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2fe8a1c9f3820abb7bb97d3d5d7cb7f4f3df0ee81f7af7f8411a4891844bf408"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "df58540719c40cdf19d024cdba427630d10203b815c9e28e3af2684bd06935e7"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "5d603530abe417d107eeb1b1c9dfb158ef9340a326319121165cbd2b7437902b"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-09T12:03:14.07355892Z | 2026-12-09T13:03:14.07355892Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-09T11:44:26.731Z. Fetched UTC: 2026-12-09T12:03:15.466771215Z. Reference-only from 2026-12-09T12:44:26.731Z; no immediate purchase advice from 2026-12-09T14:44:26.731Z. Evaluate against the reader's current clock.

Rows: 87; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 840000 | 49 | unknown | unknown | 2026-12-09T11:44:26.731Z | listed |
| 610511015 | Wrathful Ego | 5540000 | 16 | unknown | unknown | 2026-12-09T11:44:26.731Z | listed |
| 610511013 | Wrathful Mind | 4699987 | 23 | unknown | unknown | 2026-12-09T11:44:26.731Z | listed |
| 610511014 | Wrathful Will | 3500000 | 13 | unknown | unknown | 2026-12-09T11:44:26.731Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 19999 | 2 |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 350000 | 4 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 345000 | 2 |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 349799 | 2 |
| 602460006 | Sealed Dark Veil Wings | thin\_listing\_risk | 400000 | 2 |
| 610530014 | Spiritstone | thin\_listing\_risk | 650 | 1 |
| 610680051 | Raydam | thin\_listing\_risk | 3889 | 1 |
| 610680054 | Pujery | thin\_listing\_risk | 5448 | 4 |
| 610710006 | Fine Thick Balaur Horn | thin\_listing\_risk | 33332 | 2 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 75000 | 4 |
| 610710009 | Tanned Thick Balaur Leather | thin\_listing\_risk | 37000 | 4 |
| 610710010 | Tanned Hard Balaur Leather | thin\_listing\_risk | 48999 | 3 |

Showing up to 12 of 20 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
