#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
skill_path="$repo_root/skills/central-readiness-loop/SKILL.md"

if [[ ! -f "$skill_path" ]]; then
  echo "Central readiness skill is missing" >&2
  exit 1
fi

if [[ -n "${REX_SESSION:-}" ]]; then
  session_id=$REX_SESSION
else
  session_id=$(rex new 'Vetch readiness' -c "$repo_root" --json | jq -er '.session_id')
fi

rex run -s "$session_id" -c "$repo_root" --label 'Vetch readiness' \
  --keep-open --focus=false --json -- \
  "$repo_root/skills/central-readiness-loop/scripts/run-codex.sh"
