#!/usr/bin/env bash
# Wait only for the current run/attempt artifact we just uploaded.
set -euo pipefail

fail() { printf '%s\n' "$1" >&2; exit 1; }
[[ ${GITHUB_REPOSITORY:-} =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ &&
   ${GITHUB_RUN_ID:-} =~ ^[1-9][0-9]{0,14}$ &&
   ${GITHUB_RUN_ATTEMPT:-} =~ ^[1-9][0-9]{0,8}$ &&
   ${UPLOAD_ARTIFACT_ID:-} =~ ^[1-9][0-9]{0,14}$ ]] ||
  fail "Pages artifact identity is missing or invalid."

name="github-pages-$GITHUB_RUN_ATTEMPT"
for attempt in 1 2 3 4 5 6; do
  # Explicit GET: adding fields to gh api must not select its default POST.
  if ! response=$(timeout 8s gh api --method GET \
    "repos/$GITHUB_REPOSITORY/actions/runs/$GITHUB_RUN_ID/artifacts" \
    -f name="$name" -F per_page=100 2>/dev/null); then
    fail "Pages artifact lookup failed (API, permission or timeout)."
  fi
  if ! state=$(jq -er --arg name "$name" --arg id "$UPLOAD_ARTIFACT_ID" --arg run "$GITHUB_RUN_ID" '
    if type != "object" or (.artifacts | type) != "array" then "invalid"
    elif .total_count == 0 and (.artifacts | length) == 0 then "waiting"
    elif .total_count != 1 or (.artifacts | length) != 1 then "invalid"
    elif .artifacts[0] | (
      .name == $name and (.id | type) == "number" and (.id | tostring) == $id and
      (.workflow_run.id | type) == "number" and (.workflow_run.id | tostring) == $run and
      .expired == false and (.size_in_bytes | type) == "number" and .size_in_bytes > 0)
    then "verified"
    else "invalid" end
  ' <<< "$response" 2>/dev/null); then
    fail "Pages artifact lookup returned malformed metadata."
  fi
  case "$state" in
    verified) printf '%s\n' "Current Pages artifact verified."; exit 0 ;;
    waiting) if (( attempt < 6 )); then sleep 2; fi ;;
    *) fail "Pages artifact is ambiguous or does not match the current upload." ;;
  esac
done
fail "Current Pages artifact did not become visible in time."
