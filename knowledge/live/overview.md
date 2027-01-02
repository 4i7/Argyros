---
type: "Market Observation"
title: "Current market brief"
description: "Compact observation and collection state; not a trading recommendation."
status: stable
generated: { by: "process:argyros-projection" }
stale_after: "2027-01-02T13:44:24.112Z"
x-argyros-observed-at: "2027-01-02T12:44:24.112Z"
x-argyros-expired-after: "2027-01-02T15:44:24.112Z"
x-argyros-server-id: 12505
sources:
  - resource: "/data/asia-marchutan-asmodian/status.json"
    x-argyros-sha256: "cd20f6c3634cfa9c315dcc5a9519e6055f4c1705a31500adb3b44bca343a3079"
  - resource: "/data/asia-marchutan-asmodian/latest.json"
    x-argyros-sha256: "2bae54e007aec62cb5e7767613356dba8fbcccb3d6403c8de6ae733f01cb0b95"
  - resource: "/data/asia-marchutan-asmodian/report.json"
    x-argyros-sha256: "13ee88712c576a415619f3180bde1427c50cb101d951a246dbf595acd3dd8834"
  - resource: "/data/asia-marchutan-asmodian/history-summary.json"
    x-argyros-sha256: "b022f2b2b9803916dae7b28f6afde87cb12414d55ed6a8ca9b112ae26ce63c88"
  - resource: "/knowledge/source.md"
---

# Decision context

Market: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).

| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |
| --- | --- | --- | --- |
| new\_snapshot | 2027-01-02T12:55:15.408163604Z | 2027-01-02T13:55:15.408163604Z | 200 |

An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.

Observed UTC: 2027-01-02T12:44:24.112Z. Fetched UTC: 2027-01-02T12:55:16.237345704Z. Reference-only from 2027-01-02T13:44:24.112Z; no immediate purchase advice from 2027-01-02T15:44:24.112Z. Evaluate against the reader's current clock.

Rows: 93; listed: 71; listed at this observation: 71; rows with timestamped sales aggregate: 0. Listing count is not inventory units.

Source rows: 96; accepted: 93; rejected: 3; listing presence derived from captured counts: 0; unknown listing state: 0. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.

# Focus prices

| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 610610016 | Radiant Odyle | 1100000 | 34 | 10.00011000011 | 3597 | 2027-01-02T12:44:24.112Z | listed |
| 610511015 | Wrathful Ego | 2800000 | 11 | -3.448209274627086 | 3597 | 2027-01-02T12:44:24.112Z | listed |
| 610511013 | Wrathful Mind | 2044999 | 50 | 0.0488747553816047 | 3597 | 2027-01-02T12:44:24.112Z | listed |
| 610511014 | Wrathful Will | 3099999 | 42 | 11.510755395683454 | 3597 | 2027-01-02T12:44:24.112Z | listed |

Derived report aligned: true. Historical summary aligned: true.

# Screened signals

These are observed ask anomalies, not executable opportunities.

| ID | Item | Classification | Ask | Listings |
| --- | --- | --- | ---: | ---: |
| 610531001 | Fresh Raw Meat | ask\_rise\_watch | 998 | 10 |
| 610650016 | Pure Asvata Log | ask\_drop\_watch | 160000 | 5 |
| 610530008 | Artisan's Refining Stone | ask\_drop\_watch | 700000 | 9 |
| 610660025 | Sapphire Gemstone | ask\_rise\_watch | 4900 | 5 |
| 610610015 | Pure Odyle | ask\_drop\_watch | 148000 | 25 |
| 610511014 | Wrathful Will | ask\_rise\_watch | 3099999 | 42 |
| 610610016 | Radiant Odyle | ask\_rise\_watch | 1100000 | 34 |
| 516520001 | Amplify Stone (Heroic) | ask\_drop\_watch | 458888 | 17 |
| 610710008 | Fine Durable Balaur Horn | thin\_listing\_risk | 177777 | 1 |
| 610710013 | Tanned Robust Balaur Leather | thin\_listing\_risk | 190000 | 1 |
| 600590001 | Balaur's Essence | thin\_listing\_risk | 59999 | 4 |
| 602460003 | Sealed Ancient Aullaeu Wings | thin\_listing\_risk | 466666 | 3 |

Showing up to 12 of 29 signals; full detail in canonical report.json.

# Limits and navigation

World asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).
