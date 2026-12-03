---
type: Economic Model
title: Transaction cost and profitability
description: Explicit assumptions for conservative server-market screening.
status: draft
tags: [fees, roi, analysis]
sources:
  - resource: /internal/analysis/analysis.go
  - resource: /README.md
---

# Assumptions and formula

The current screening model assumes a 10% local sales tax and an additional 2% listing fee calculated on the sale ask. These are model inputs, not an independently reverified current game rule. World-market tax has been reported as 20%; world registration fee, caps, rounding, currency and tradeability are not yet verified. Repeated listing fees are additional costs.

Let B be the acquisition cost and S the proposed sale price. Under the local model:

* Net profit = 0.88 S - B.
* Capital deployed = B + 0.02 S.
* ROI = net profit / capital deployed.
* A 10% ROI requires S >= 1.1 B / 0.878, rounded up conservatively.

The implementation rounds fractional unit acquisition cost up first. The target sale ask is not a forecast or a verified achievable sale.

# Interpretation

At least five listings and a one-hour comparison basis of 45–75 minutes are screening guards, not evidence of volume. Absolute ask changes of at least 8% are watch signals. A thin listing book can display extreme prices without any completed sale. Do not infer a profitable trade from an earlier asking price.

[Research gaps](research-gaps.md) · [Live market](live/overview.md)
