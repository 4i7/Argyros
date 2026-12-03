---
type: Research Backlog
title: Economic evidence gaps
description: Explicitly separate missing evidence from negative findings.
status: stable
tags: [coverage, uncertainty]
sources:
  - resource: /docs/architecture.md
---

# Required evidence before expanding claims

| Scope | Current limitation | Acceptance evidence |
| --- | --- | --- |
| Local market | Live collection and long-run continuity require actual observations | Successful persisted observations with capture times and CI |
| World Market | No verified numeric ID or live asks | Source mapping, market-specific capture, comparable times |
| Depth | No verified quantity ladder in current collection | Actual levels, timestamps, completeness and cumulative cost |
| Sales | No verified transaction-level series | Defined aggregate semantics and independently timestamped sales statistics |
| Crafting | No validated complete recipe or proc model | Recipe quantities, paths, probability, output tradeability and opportunity cost |
| Fees | Model assumptions only | Current official or game UI evidence for each fee and rounding rule |
| Liquidity | No completed sales evidence from asks | Actual turnover evidence; never equate listing disappearance to sale |

No item is declared impossible to trade merely because its evidence is missing. Do not invent recipe or market mappings. Add sourced concepts when evidence supports them, not to fill empty directories.

[Market](market.md) · [Economics](economics.md) · [Reader contract](reader-contract.md)
