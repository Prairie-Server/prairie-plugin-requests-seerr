#!/usr/bin/env bash
# Fail if total statement coverage is below COVER_MIN (percent).
set -euo pipefail
COVER_MIN="${COVER_MIN:-95}"
PROFILE="${1:-coverage.out}"
if [[ ! -f "$PROFILE" ]]; then
  echo "coverage profile missing: $PROFILE" >&2
  exit 1
fi
# Counted from the profile: `go tool cover -func` rounds 94.95 up to 95.0.
total="$(awk 'NR > 1 { stmts[$1] = $2; if ($3 > 0) hit[$1] = 1 }
  END {
    for (b in stmts) { all += stmts[b]; if (b in hit) covered += stmts[b] }
    if (all > 0) printf "%.6f", 100 * covered / all
  }' "$PROFILE")"
if [[ -z "$total" ]]; then
  echo "could not parse total coverage from $PROFILE" >&2
  exit 1
fi
awk -v total="$total" -v min="$COVER_MIN" 'BEGIN {
  if (total+0 < min+0) {
    printf "coverage %.2f%% is below required %.1f%%\n", total, min > "/dev/stderr"
    exit 1
  }
  printf "coverage %.2f%% (min %.1f%%)\n", total, min
}'
