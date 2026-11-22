#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
skill_path="$repo_root/skills/central-readiness-loop/SKILL.md"
run_dir="$repo_root/bin/central-readiness/$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$run_dir"

prompt="Read $skill_path first. Run the first central readiness pass defined there. Codex has already placed you in an isolated worktree; use it unless sandbox permissions prevent necessary Git operations. Preserve the user's existing working tree. Use only OpenAI models. Return the report path, exact checks run, any changes, and remaining gates."

codex -a on-request exec -C "$repo_root" --worktree -s workspace-write \
  --json -o "$run_dir/final.md" "$prompt" \
  | tee "$run_dir/events.jsonl" \
  | jq -r 'select(.type == "item.completed" and .item.type == "agent_message") | .item.text'

echo "Final report: $run_dir/final.md"
echo "Event log: $run_dir/events.jsonl"
