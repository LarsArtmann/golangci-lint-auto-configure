# Archive Manifest — docs/status/archived/

One line per archived report: filename → classification + deciding reason
(the sweep's record, per the docs-health archive-manifest rule). Moved here by
`docs-gates archive --apply` on 2026-12-11; each file carries a
`> **Live remainder:**` banner above its title.

Older fully-resolved reports live in [`../../archive/status/`](../../archive/status/)
(the pre-gate archive location; see the sweep manifests in
[`../README.md`](../README.md)).

| File                                                                            | Classification | Deciding reason                                                                                                                                                    |
| ------------------------------------------------------------------------------- | -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 2026-10-11_19-39_gci-removed-from-formatter-force-enable-stack                  | ARCHIVE        | 29 §f items + the 3 owner questions resolved inline (done / routed / NOT-DO / Won't-implement); done-summary tables struck                                         |
| 2026-10-13_16-02_noinlineerr-force-disabled-across-go-appkit                    | ARCHIVE        | 26 §f table rows resolved (go-appkit verified live: 0 noinlineerr findings in flightrecorder and otel); header metadata table is a ledger-exempt field/value block |
| 2026-10-14_16-32_declarative-reconciler-p5-closeout-through-p8                  | ARCHIVE        | remaining §f items 4, 5, 7, 11 resolved; gate-results table struck                                                                                                 |
| 2026-11-02_00-18_audit-invocations-cqrs-otel-self-review                        | ARCHIVE        | 15 numbered items resolved (Recorder API, action vocabulary, installhook spec verified in code; open ideas routed to TODO_LIST)                                    |
| 2026-11-02_01-19_docs-health-fifth-sweep-all-2026-0x-resolved                   | ARCHIVE        | §f 1-7 resolved (nix flake check green on e602079 in a clean clone; the two owner acts closed as Won't-implement with the parked decision packet named)            |
| 2026-11-02_03-10_SUPERB-otel-execution-mid-flight-status                        | ARCHIVE        | every §f item already struck by the completion addendum; nothing left open                                                                                         |
| 2026-11-02_06-09_fleet-convergence-d0-green-t1-t2-landed-t3-mid-flight          | ARCHIVE        | 29 §f rows + 3 owner questions resolved (T-tasks matched to CHANGELOG 0.12.0 / CI run 47743309803; T16/T17 routed to TODO_LIST)                                    |
| 2026-11-02_10-17_superb-m4-m10-complete-ci-green                                | ARCHIVE        | no §f list; commit table struck; the user-gated bullets are already parked in ROADMAP/TODO_LIST/SECURITY.md                                                        |
| 2026-11-02_10-34_fleet-sweep-batches-1-2-pushed-probe-contamination-root-caused | ARCHIVE        | §f prefixes, routed items and 3 owner questions resolved; done-summary table struck                                                                                |
| 2026-11-02_13-12_fleet-sweep-complete-143-repos                                 | ARCHIVE        | result report with no forward-looking list; both tables are result ledgers (check-rows:ledger); the local catch-up residue is pointed at its TODO_LIST rows inline |
