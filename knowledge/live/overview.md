---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-03T13:10:51.111Z"
x-argyros-observed-at: "2026-12-03T12:10:51.111Z"
x-argyros-expired-after: "2026-12-03T15:10:51.111Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "0ffe68fd377b84af7d1f92a72109f1225dd227b7f5fdec2f87f2a8ddae1d7b35"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "fd3f827c3670a98cb69473912bef18d18aeea2588118a20f415c5975ff166675"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "4fca4b9c920fdb1c2e24fbf5b1f7e2badd5720588b399e5c9ce2721bf9023f37"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "22355f2b8e913c4d308bdb6b6bc9d8d7531e4a3f8b1865b9d33831c84b326895"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-03T12:26:02.670951755Z | 2026-12-03T13:26:02.670951755Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-03T12:10:51.111Z. Fetched UTC: 2026-12-03T12:26:06.35908201Z. Reference-only from 2026-12-03T13:10:51.111Z; no immediate purchase advice from 2026-12-03T15:10:51.111Z. Evaluate against the reader's current clock.

Rows: 87; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 780000 | 83 | 0 | 3597 | 2026-12-03T12:10:51.111Z | listed |
| 610511015 | Wrathful Ego | 4456890 | 72 | -3.111044830889057 | 3597 | 2026-12-03T12:10:51.111Z | listed |
| 610511013 | Wrathful Mind | 4350000 | 38 | -1.8058025772929418 | 3597 | 2026-12-03T12:10:51.111Z | listed |
| 610511014 | Wrathful Will | 3444444 | 68 | -1.2727410308502978 | 3597 | 2026-12-03T12:10:51.111Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 800000 | 1 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 3 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 2 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 200 | 1 |
| 610650015 | Pure Yggdrasil Log | thin\_listing\_risk | 500 | 2 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 350000 | 1 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 807 | 2 |
| 610660034 | Radiant Sapphire Gemstone | thin\_listing\_risk | 1000000 | 4 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670042 | Targena | thin\_listing\_risk | 100 | 1 |
| 610670043 | Azpha | thin\_listing\_risk | 4397 | 1 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 2 |

Showing up to 12 of 35 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
