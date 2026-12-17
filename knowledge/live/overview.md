---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-17T10:44:26.428Z"
x-argyros-observed-at: "2026-12-17T09:44:26.428Z"
x-argyros-expired-after: "2026-12-17T12:44:26.428Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "43df8aa7a20fe1260491661b5d5c8deddfd77462563755f66590f16033f33b64"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "1e08d4aa3512eea3819bbf7a3199d592b24117c23d609e787bfed799c6efe5b3"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "e6d48715b2e4795489d73169b22ac42e9e6b41b607fe338a4a2d0fe89718552d"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "f81c0c0c4135adfa349c5f90bae740fa24395e5b2f4c4b57a045dde38e6a080c"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-17T10:02:27.832289584Z | 2026-12-17T11:02:27.832289584Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-17T09:44:26.428Z. Fetched UTC: 2026-12-17T10:02:28.601722753Z. Reference-only from 2026-12-17T10:44:26.428Z; no immediate purchase advice from 2026-12-17T12:44:26.428Z. Evaluate against the reader's current clock.

Rows: 91; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 93; accepted: 91; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 945000 | 47 | unknown | unknown | 2026-12-17T09:44:26.428Z | listed |
| 610511015 | Wrathful Ego | 4459000 | 2 | unknown | unknown | 2026-12-17T09:44:26.428Z | listed |
| 610511013 | Wrathful Mind | 3880000 | 15 | unknown | unknown | 2026-12-17T09:44:26.428Z | listed |
| 610511014 | Wrathful Will | 4500000 | 6 | unknown | unknown | 2026-12-17T09:44:26.428Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 595000 | 4 |
| 610511015 | Wrathful Ego | thin\_listing\_risk | 4459000 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 125000 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 920000 | 4 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 6600 | 1 |
| 610660031 | Pure Sapphire Gemstone | thin\_listing\_risk | 220000 | 4 |
| 610660032 | Pure Diamond Gemstone | thin\_listing\_risk | 170000 | 4 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 200000 | 2 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 979998 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4599 | 2 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
