# Fleet sweep 2026-11-02: audit trail

Working files of the 2026-11-02 fleet convergence sweep (143 repos, plan
`docs/status/2026-11-02_21-55_plan-executed-v0.12.0-shipped-post-mortem.md`).
They were written to a scratch workspace under `~/.cache/glac-fleet/` and moved
here on 2026-11-29 when that workspace was retired (its ~25G of repo clones
were deleted; every commit in them was already on GitHub).

| File                                                                                        | Content                                                                        |
| ------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| `inventory.txt`, `eligible.txt`, `skips.txt`, `chunk1-8.txt`                                | which repos were swept, in which batch                                         |
| `results.tsv`, `push-results.tsv`, `sync-results.tsv`                                       | per-repo outcome ledgers                                                       |
| `converged.txt`, `drifted-remaining.txt`, `gatedirty.txt`                                   | end state after the last batch                                                 |
| `diffs/`, `diffs2/`                                                                         | the `.golangci.yml` and formatter diff written per repo                        |
| `logs/`                                                                                     | `golangci-lint-auto-configure configure` output per repo                       |
| `*.log.txt`                                                                                 | batch, sync and clone logs                                                     |
| `phaseA.sh`, `phaseB.sh`, `batch_push.sh`, `sync_push.sh`, `sync_push_v3.sh`, `classify.py` | the sweep scripts; `sync_push_v3.sh` is the final protocol (AGENTS.md rule 35) |
| `live-v2.15-schema.json`, `v0.12.0-notes.md`                                                | upstream schema the sweep targeted, release notes draft                        |

The throwaway cosign key pair that also lived in the workspace was not kept.
