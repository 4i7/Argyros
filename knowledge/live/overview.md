---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-26T07:44:26.241Z"
x-argyros-observed-at: "2026-12-26T06:44:26.241Z"
x-argyros-expired-after: "2026-12-26T09:44:26.241Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "71291bfd4c7adb7816e4ae7f8236e583ba81d70e40460b85b5c074232e1a7e4f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "39ffaff4805c5945e26c7661c77c7b5bca1c11ed01bbdc8f76945b5d285b017a"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "21215f125d70b0276f6b8a4a814a471a65eb653541b9615fa41dbf8564735e50"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "0382f2182a4b91a6ff07ec23deb74fc1a686a224cc94319ef7f9923e5f15f7f6"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-26T06:48:43.018231603Z | 2026-12-26T07:48:43.018231603Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-26T06:44:26.241Z. Fetched UTC: 2026-12-26T06:48:44.018630573Z. Reference-only from 2026-12-26T07:44:26.241Z; no immediate purchase advice from 2026-12-26T09:44:26.241Z. Evaluate against the reader's current clock.

Rows: 93; listed: 70; listed at this observation: 70; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1000000 | 10 | unknown | unknown | 2026-12-26T06:44:26.241Z | listed |
| 610511015 | Wrathful Ego | 2666666 | 50 | unknown | unknown | 2026-12-26T06:44:26.241Z | listed |
| 610511013 | Wrathful Mind | 2100000 | 57 | unknown | unknown | 2026-12-26T06:44:26.241Z | listed |
| 610511014 | Wrathful Will | 2700000 | 36 | unknown | unknown | 2026-12-26T06:44:26.241Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460002 | Sealed Blue Wave Wings | thin\_listing\_risk | 579989 | 2 |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 645000 | 2 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 89000000 | 3 |
| 610530008 | Artisan's Refining Stone | thin\_listing\_risk | 590000 | 4 |
| 610530014 | Spiritstone | thin\_listing\_risk | 1294 | 4 |
| 610620013 | Orichalcum Ore | thin\_listing\_risk | 5800 | 3 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 200000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 988888 | 2 |
| 610670041 | Aria | thin\_listing\_risk | 100 | 1 |
| 610670044 | Calendula | thin\_listing\_risk | 4300 | 2 |
| 610670048 | Fresh Calendula | thin\_listing\_risk | 8799 | 1 |
| 610680053 | Conide | thin\_listing\_risk | 3980 | 1 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
