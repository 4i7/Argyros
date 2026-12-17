---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-17T12:44:24.879Z"
x-argyros-observed-at: "2026-12-17T11:44:24.879Z"
x-argyros-expired-after: "2026-12-17T14:44:24.879Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "2f9b3606c4e6cb6399e4a6ccc341489f8fd7f321175d027b98b07618d343c44f"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "58811e24cfc272684d74551cd3284d509a654a7279165508c684b8396a3e10a7"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "26d7845afaaee8a138e2ba19b148aa6655f6b5fd9b8ae708963a5d2a10c4624e"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "f27e2f0b8efbd9b48459d312fc736d47adce8f035eb1844b63c9d57f1b585666"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-17T12:02:46.612463483Z | 2026-12-17T13:02:46.612463483Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-17T11:44:24.879Z. Fetched UTC: 2026-12-17T12:02:47.556587067Z. Reference-only from 2026-12-17T12:44:24.879Z; no immediate purchase advice from 2026-12-17T14:44:24.879Z. Evaluate against the reader's current clock.

Rows: 92; listed: 69; listed at this observation: 69; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 94; accepted: 92; rejected: 2; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 920000 | 38 | unknown | unknown | 2026-12-17T11:44:24.879Z | listed |
| 610511015 | Wrathful Ego | 4389989 | 14 | unknown | unknown | 2026-12-17T11:44:24.879Z | listed |
| 610511013 | Wrathful Mind | 3880000 | 26 | unknown | unknown | 2026-12-17T11:44:24.879Z | listed |
| 610511014 | Wrathful Will | 4100000 | 13 | unknown | unknown | 2026-12-17T11:44:24.879Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 602460004 | Sealed Forest Spirit Wings | thin\_listing\_risk | 599999 | 4 |
| 602460005 | Sealed Kromede Wings | thin\_listing\_risk | 594999 | 4 |
| 610511037 | Rampaging Fearsome Mind | thin\_listing\_risk | 65000000 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650014 | Fine Asvata Log | thin\_listing\_risk | 11000 | 1 |
| 610650016 | Pure Asvata Log | thin\_listing\_risk | 160000 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610650018 | Radiant Asvata Log | thin\_listing\_risk | 1000000 | 2 |
| 610660029 | Fine Diamond Gemstone | thin\_listing\_risk | 3800 | 2 |
| 610660030 | Fine Ruby Gemstone | thin\_listing\_risk | 6600 | 2 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 200000 | 4 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 979998 | 1 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
