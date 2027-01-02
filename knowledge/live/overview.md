---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2027-01-02T00:44:25.144Z"
x-argyros-observed-at: "2027-01-01T23:44:25.144Z"
x-argyros-expired-after: "2027-01-02T02:44:25.144Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "e4583106fd11ac154e19a878e5d980a71c181eca786b72dc800ace411d225f16"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "3e92e6f94787e9e17dfd2ef92c65135e9624e982592b2286d90ffe6c10999d11"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "dcf0e2ad0e5438532cfb52733a6f037a6bae6293137c10409e0201b569097c67"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "5e3dfafe8aeee64d72ded23fd4e7de8f236161923f539d16179abb1bf7c05d53"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2027-01-02T00:06:48.975599839Z | 2027-01-02T01:06:48.975599839Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2027-01-01T23:44:25.144Z. Fetched UTC: 2027-01-02T00:06:50.065336422Z. Reference-only from 2027-01-02T00:44:25.144Z; no immediate purchase advice from 2027-01-02T02:44:25.144Z. Evaluate against the reader's current clock.

Rows: 93; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1080000 | 28 | unknown | unknown | 2027-01-01T23:44:25.144Z | listed |
| 610511015 | Wrathful Ego | 2977775 | 21 | unknown | unknown | 2027-01-01T23:44:25.144Z | listed |
| 610511013 | Wrathful Mind | 2200000 | 36 | unknown | unknown | 2027-01-01T23:44:25.144Z | listed |
| 610511014 | Wrathful Will | 2980000 | 9 | unknown | unknown | 2027-01-01T23:44:25.144Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460001 | Sealed Black Fragment Wings | thin\_listing\_risk | 549999 | 4 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 989998 | 3 |
| 610660026 | Diamond Gemstone | thin\_listing\_risk | 6000 | 1 |
| 610660035 | Radiant Diamond Gemstone | thin\_listing\_risk | 1388887 | 3 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 999998 | 2 |
| 610670044 | Calendula | thin\_listing\_risk | 5090 | 2 |
| 610680043 | Coriolus | thin\_listing\_risk | 100 | 1 |
| 610680050 | Ohkra | thin\_listing\_risk | 4800 | 4 |
| 610710007 | Fine Hard Balaur Horn | thin\_listing\_risk | 177777 | 3 |
| 610710012 | Fine Robust Balaur Horn | thin\_listing\_risk | 175000 | 3 |
| 610730011 | Asvata Wood | thin\_listing\_risk | 15900 | 3 |
| 610730016 | Sapphire Decoration | thin\_listing\_risk | 13000 | 3 |

Showing up to 12 of 19 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
