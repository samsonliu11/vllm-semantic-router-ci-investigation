# Files in `latex/code/`

These files are typeset as listings in the report.

## Excerpts of vLLM Semantic Router source code

The `.go` files are verbatim line ranges of
[vllm-project/semantic-router](https://github.com/vllm-project/semantic-router)
at commit `e1e19724c35e854b1c4e2bc73d0f831c0f7d4857`, under
`src/semantic-router/pkg/extproc/`. They were extracted with `git show` and
are unmodified. That project is licensed under the Apache License, Version 2.0;
a copy of the project's license file is in `LICENSE-Apache-2.0.txt`.

| File | Source file | Lines |
|---|---|---|
| `test-L139-L150.go` | `router_routing_memory_turns_test.go` | 139–150 |
| `fixture-L28-L40.go` | `router_replay_run_display_test.go` | 28–40 |
| `runs-L25-L26.go` | `router_replay_runs.go` | 25–26 |
| `runs-L56-L70.go` | `router_replay_runs.go` | 56–70 |
| `runs-L84-L87.go` | `router_replay_runs.go` | 84–87 |
| `filter-L360-L363.go` | `router_replay_api.go` | 360–363 |
| `window-L93-L97.go` | `router_routing_memory_api.go` | 93–97 |
| `runs-test-L143-L144.go` | `router_replay_runs_test.go` | 143–144 |
| `scans-L43-L64.go` | `router_replay_window_scans.go` | 43–64 |
| `router-L129-L133.go` | `router.go` | 129–133 |

## Other files

- `Proposed-Upstream-Fix.patch` and `Maintainer-Comment.txt` are identical
  copies of the files of the same name at the top of the bundle.
- `local-failure-e1e19724c.txt` is lines 2–12 of
  `evidence/local-runs/targeted_base.txt` (a redacted copy; see the report,
  Section 10.3).
- `ci-failure-run49555678529.txt` is lines 1062–1069 of
  `evidence/ci-logs/pr9011-run49555678529-job152581869335-router-contracts.log`,
  with the job, step and timestamp prefixes removed.
