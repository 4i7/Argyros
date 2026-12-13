---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2026-12-13T08:44:26.112Z"
x-argyros-observed-at: "2026-12-13T07:44:26.112Z"
x-argyros-expired-after: "2026-12-13T10:44:26.112Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "116a8b1975f6926923a27ce41e3c3fc566307ecbdfd6f3a2b70e9b9516d019b3"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "9a271b7dee908c399229619d7b284a1630bc153c06e61213e7f2bf5b05a26134"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "c2b193e6be5e6f13cc2e8bc02be0c6fb4821c766570ee3261f7c9cfcad11ba78"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "4f4f452392adf060df034f6b61c5a84bee96dcd6c6a9bd12d85721170c7a5468"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2026-12-13T08:02:24.86388368Z | 2026-12-13T09:02:24.86388368Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2026-12-13T07:44:26.112Z. Fetched UTC: 2026-12-13T08:02:26.367067665Z. Reference-only from 2026-12-13T08:44:26.112Z; no immediate purchase advice from 2026-12-13T10:44:26.112Z. Evaluate against the reader's current clock.

Rows: 87; listed: 68; listed at this observation: 68; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 88; accepted: 87; rejected: 1; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 988888 | 3 | unknown | unknown | 2026-12-13T07:44:26.112Z | listed |
| 610511015 | Wrathful Ego | 4699999 | 65 | unknown | unknown | 2026-12-13T07:44:26.112Z | listed |
| 610511013 | Wrathful Mind | 3850000 | 80 | unknown | unknown | 2026-12-13T07:44:26.112Z | listed |
| 610511014 | Wrathful Will | 3100000 | 50 | unknown | unknown | 2026-12-13T07:44:26.112Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531002 | Fresh Fruit | thin\_listing\_risk | 1350 | 3 |
| 610610016 | Radiant Odyle | thin\_listing\_risk | 988888 | 3 |
| 610650011 | Yggdrasil Log | thin\_listing\_risk | 100 | 2 |
| 610650013 | Fine Yggdrasil Log | thin\_listing\_risk | 977 | 1 |
| 610650017 | Radiant Yggdrasil Log | thin\_listing\_risk | 300000 | 1 |
| 610660027 | Ruby Gemstone | thin\_listing\_risk | 2990 | 2 |
| 610660033 | Pure Ruby Gemstone | thin\_listing\_risk | 165000 | 3 |
| 610660036 | Radiant Ruby Gemstone | thin\_listing\_risk | 1050000 | 3 |
| 610670043 | Azpha | thin\_listing\_risk | 6499 | 2 |
| 610670045 | Fresh Aria | thin\_listing\_risk | 200 | 2 |
| 610670047 | Fresh Azpha | thin\_listing\_risk | 12488 | 4 |
| 610680051 | Raydam | thin\_listing\_risk | 4399 | 1 |

Showing up to 12 of 21 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
