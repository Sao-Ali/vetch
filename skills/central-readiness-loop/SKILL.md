---
name: central-readiness-loop
description: Run a bounded Codex readiness pass for Vetch's central Kubernetes and KubeVirt inference path before edge integration. Use for the pre-edge baseline and follow-up central fixes, not edge-device tests.
---

# Central readiness loop

The first pass establishes a reviewable baseline. Treat one pass as one scoped task,
not permission to pick unrelated backlog items. Work in an isolated checkout so
the user's current branch changes remain intact. Rex hosts the local Codex terminal;
it does not judge whether Vetch works.

## First pass

Inspect the repository and record which central acceptance checks have current
evidence. Check the source and tests before trusting historical validation notes.
The exit condition is a concise readiness report with each check marked PASS,
FAIL, or NOT RUN, an evidence pointer, and a prioritized list of concrete gaps.
Do not declare Vetch ready for edge work merely because unit tests pass.

Cover the controller/API, guest/agent, gateway, generated files, and the real
resource-to-response path. Distinguish envtest evidence from a live KubeVirt
check. Include one and two workers, admission under concurrency, crash and
restart recovery, ownership, and cleanup. Include persistent-host reboot,
backup/restore, and private client access as separate gates; report them NOT RUN
unless actually verified. Do not run edge-device tests in this pass.

Run applicable repository checks from `AGENTS.md`. A live check may use only a
new dedicated Kind cluster on the Linux server. Confirm the exact context before
each cluster mutation, record the commands and results, and remove only the
dedicated test cluster and artifacts created for this pass. Never change a
development or production cluster. A host reboot is outside this pass.

This Mac has an SSH alias `vetch-linux` for the Linux server. Check that path
with a read-only, noninteractive SSH command before concluding the host is
unreachable; Rex's remote-host list is separate from SSH. If a local test fails
only because the Codex sandbox denies loopback binds, rerun it with the needed
execution permission or on the authorized Linux host. Record sandbox failures
separately from product failures.
Inspect the server's existing repository and clusters before a live check, then
use a fresh isolated source checkout and cluster for the current commit. Do not
update or clean the server's existing repository. Record its source SHA, the
cluster context, and what was removed during cleanup.

## Loop rule

For each finding, reproduce or gather direct evidence, make the smallest
authorized change, run the relevant verifier, and record the result. Discard a
change that does not improve the measured outcome. Stop when the exit condition
is met or a blocker requires a user decision; do not relax the condition. Keep
one decision row per meaningful iteration in an ignored local log.

The user permits edits, verification, commits on a task branch, and a draft PR.
Do not merge or push to `main`. Do not commit unrelated changes. Do not publish
the ignored local documents under `.local/`. Do not treat this skill as
authorization for a persistent deployment, host reboot, or edge-device changes.

For the first pass, prefer a report and a small verified fix over a broad
refactor. The existing `skills/verify-before-commit/SKILL.md` describes the
repository check and secret-hygiene gate; read it before any commit or draft PR.
