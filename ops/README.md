# Collection wake-up contract

Cron wakeups at UTC minutes 12, 27, 42 and 57 are redundant checks, not API polling at 15-minute intervals. The existing durable status guard and serialized collector enforce the minimum one-hour attempt interval and Retry-After/backoff.

A scheduled AI agent may independently request collection BEFORE analysis when the durable status is due. Add one new file ops/wake/YYYY-MM-DD/HH.json per UTC hour (schema_version:1, requested_at: RFC3339 actual UTC time). Check current main, do not overwrite an existing slot, never edit the attempt guard, and use normal compare-and-swap commits. A wake request is not an observation. Do not fabricate or backfill slots. Read the resulting main/status/latest and collection job result if available, then pin the newest observed commit for analysis. Limit status polling to a few reads; if the result is pending or blocked, publish the latest verified observation with its lag explicitly, not a claim of successful collection. Never send an API request from the AI. Analysis publication does not trigger collection; it triggers Pages independently. No extra AI task or service is required.

Cron is best effort, and the AI task's schedule is not a hard real-time SLA. A wake does not override a failure backoff. Do not rapidly retry failed GitHub operations.

No-op wakeups skip collection tests, market requests, OKF generation and Pages rebuild. A completed collection's Pages workflow checks whether its persistence step ran successfully. Report pushes deploy independently. Do not interpret a skipped wakeup as a collection failure or a new observation.
