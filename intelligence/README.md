# Public hourly AI analysis archive

One immutable public JSON document per UTC analysis hour: YYYY-MM-DD/HH.json.
Do not store private character names, holdings, chat transcripts, account information, credentials, or personal trading strategy. Public market analysis only. The AI writer must use the exact commit it actually read, not the commit containing the report itself. Do not synthesize earlier runs. A no-update report records an actual check, not a claim of unchanged prices.

Required fields:
- schema_version: 1
- source_commit: exact 40-character main SHA used as evidence
- analyzed_at: actual RFC3339 analysis timestamp
- observed_at: actual market observation timestamp or null when unavailable
- outcome: market_analysis | no_update | coverage_issue
- summary: concise Japanese public summary (plain text)
- findings: array of objects {title, detail, item_id} (item_id is a numeric ID or null)
- limitations: array of Japanese plain-text strings

Keep a report under 256 KiB, with at most 20 findings and 20 limitations. No HTML, Markdown dependencies or executable content. Separate facts from hypotheses, show actual market/time, avoid purchase advice from stale data or missing depth. If the slot already exists, do not overwrite; use the existing record. The public site renders all reports as HTML and links to the source commit. The report publication is independent of notification: a quiet check can be recorded without sending a message. If GitHub writing is unavailable, never claim publication; missing hours are honest gaps.

The site's builder checks schema, slot and source SHA syntax. It does not attest the truth of AI prose or independently prove the source commit's contents; readers can follow the pinned link.
