# Central readiness handoff (2026-11-22 UTC)

This records the first central-only agent-loop pass on `feat/finish-cloud-stuff`.
It is a checkpoint for the next session, not a claim that edge testing is ready.
Do not repeat the completed one-worker live demo unless a later change affects it.

## Changes on this branch

- `efb0d8a` added `skills/central-readiness-loop/` with the bounded loop, Rex launcher, evidence rules, and isolated-cluster requirement.
- `09f84b7` removed duplicate worker CEL validation markers and regenerated the CRD.
- `6dedd47` taught the loop to use the working `vetch-linux` SSH alias for live central checks. Rex has no configured remote host; that does not mean SSH is unavailable.
- These commits are local to the feature branch. Nothing was pushed or merged to `main`.
- Existing user edits and deletions under `README.md` and `docs/` were left unstaged and untouched.

## Completed verification

On the Mac, `make manifests generate`, `make lint-fix`, `make test`, `git diff --check`, `bash -n` on both loop scripts, and the skill-creator validator passed. The Go test run included envtest. The first Codex pass could not bind the envtest loopback listener inside its own sandbox; the same tests passed when rerun in the authorized Mac environment.

On the Linux host, source at commit `6dedd47` was transferred to an isolated temporary directory. The existing `/home/ali/vetch` checkout was not changed. An isolated Kind cluster named `vetch-readiness-6dedd47` used its own kubeconfig. The NixOS guest QCOW2 and controller image built successfully. KubeVirt v1.9.0 became Available. The Vetch controller and gateway rolled out. A `VirtualInferenceCluster` with one 2-vCPU, 4-GiB NixOS VM and one CPU worker reached `Available=True`; `VMReady`, `AgentReachable`, `ConfigApplied`, and `WorkersReady` were also True. Status reported `readyWorkers: 1` and `appliedGeneration: 1`. The owned VM, Service, Secret, and NetworkPolicy all had the parent UID as controller owner.

The gateway returned HTTP 200 for `/infer` with model `Qwen/Qwen3-0.6B`, backend `default/local-inference`, `worker-0`, and the text “Hello! How can I assist you today?” This proves one actual prompt reached the loaded worker through the gateway. It does not prove NetworkPolicy enforcement; that depends on the CNI.

The live session was stopped immediately after that request at the user's direction. **Not run:** two-worker capacity, concurrent admission and explicit rejection, ambiguous-outcome retry behavior, worker or VM recovery, persistent-host reboot, backup/restore, private-access acceptance, and any edge test. Treat these as open gates, not failures.

## Cleanup and resource notes

The dedicated Kind cluster was deleted and `kind get clusters` returned `No kind clusters found.` The test-tagged Docker controller image was removed. The temporary port-forward process had already exited. At peak, the host had about 3.6 GiB free; after deleting the cluster it had about 13 GiB free. Guest packaging briefly consumed substantial disk. The Nix output was removed after its OCI layer was created, and the OCI package was removed after import. Avoid retaining all copies at once in the next live run.

The temporary source/kubeconfig directory `/tmp/vetch-central-readiness.kuTi8X` was removed and verified absent. The dedicated Rex session was closed. No dev/prod cluster was touched.

## Resume prompt

> Continue the central-readiness work on `feat/finish-cloud-stuff` from `docs/central-readiness-handoff.md` and `skills/central-readiness-loop/SKILL.md`. Preserve the existing unstaged README/docs changes and do not merge or push to main. The Mac generation/lint/tests and one-worker KubeVirt gateway demo already passed; do not rerun them without a code change or a concrete new risk. First verify cleanup from the previous pass and available Linux disk space. Then choose the smallest remaining central gate: two-worker capacity with concurrency/admission behavior, followed by recovery. Use only a dedicated disposable Kind cluster with an explicit kubeconfig on `vetch-linux`, clean it and all temporary artifacts after the run, and record PASS/FAIL/NOT RUN with exact evidence. Keep edge registration and edge-device tests out of scope. You may edit, verify, and commit on the feature branch or create a draft PR; do not merge to main.

To start a fresh Rex/Codex loop later from the Mac, run `skills/central-readiness-loop/scripts/start.sh` in this repository. Read its skill first. The previous Rex session and Codex run were stopped; start a new pass rather than resuming the interrupted run.
