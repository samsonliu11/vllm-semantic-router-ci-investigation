# CI Failure Investigation — PR #9011

## Root Cause Analysis of an Upstream Replay Runs Test Regression

**Samson Liu** ([@samsonliu11](https://github.com/samsonliu11)), Independent Open Source Contributor
December 15, 2026

| Version | Date | Comments |
|---|---|---|
| 1.0 | December 15, 2026 | Initial investigation report (Markdown edition) |
| 1.1 | December 15, 2026 | LaTeX edition on the NorLab template; wording and accuracy revisions |

This file is the Markdown text of version 1.1. `CI-Investigation-Report-9011.pdf` is typeset from the LaTeX sources in `latex/` and has the same content.

| Item | Value |
|---|---|
| Project | vLLM Semantic Router ([vllm-project/semantic-router](https://github.com/vllm-project/semantic-router)) |
| Pull request | [#9011](https://github.com/vllm-project/semantic-router/pull/9011) – [Bug] Preserve modelRef reasoning_description during DSL round trips |
| Failed job | Run [49555678529](https://github.com/vllm-project/semantic-router/actions/runs/49555678529), job [152581869335](https://github.com/vllm-project/semantic-router/actions/runs/49555678529/job/152581869335): CI / Tests / Components / Router / Router Contracts |
| Failing test | `pkg/extproc`, `TestAReplayRunLinksItsRoutingMemory`, `router_routing_memory_turns_test.go:146` |
| Report ID | SR-CI-9011 |
| Investigation date | December 15, 2026 |

*This is an independent technical report by an open source contributor. It is not an official publication of, and is not endorsed by, the vLLM project, the Northern Robotics Laboratory (NorLab) or Université Laval. Only the MIT-licensed NorLab report template is reused, for its layout and typography.*

## Abstract

The Router Contracts job of pull request [#9011](https://github.com/vllm-project/semantic-router/pull/9011) in vLLM Semantic Router failed because the test `TestAReplayRunLinksItsRoutingMemory` received an empty Replay runs list. This report traces the failure to the combination of two upstream changes merged on 2026-12-15, about 100 minutes apart. [#8912](https://github.com/vllm-project/semantic-router/pull/8912) added the test, which lists the runs of a fixture timestamped 2026-11-16; [#8994](https://github.com/vllm-project/semantic-router/pull/8994) made the runs list default to the last 24 h. Under the tested conditions the failure is deterministic. The targeted test passed in 20 of 20 runs on the commit immediately before #8994, and in none of 30 on the CI base, none of 30 on the CI merge commit and none of 15 on `main`. `pkg/extproc` has no build or test dependency on `pkg/dsl`, the only package #9011 changes, and the same failure appears in CI runs of unrelated pull requests. A one-line, test-only change makes the test request the existing `replayRunsEver` helper, an explicit 3650-day query window. It passed the targeted test in 20 of 20 runs and 33 related tests on two revisions, locally on macOS; it has not been run in Linux CI. No changes to #9011 are indicated to resolve this specific CI failure.

## 1 Executive Summary

**Scope.** This report examines why job [152581869335](https://github.com/vllm-project/semantic-router/actions/runs/49555678529/job/152581869335) of run [49555678529](https://github.com/vllm-project/semantic-router/actions/runs/49555678529) failed for pull request #9011. It asks whether the failure is attributable to that pull request, and which change resolves it. All evidence was collected on 2026-12-15. No test was re-run to produce this edition: every result below comes from the evidence index in Appendix B.

**Principal findings.**

1. **Failure.** The assertion `require.NotEmpty(t, runs.Data)` at `router_routing_memory_turns_test.go:146` received an empty list. The assertion, line and message are identical in CI and in local reproduction.
2. **Cause.** The test, added by #8912, requests the runs list without a `since` parameter. #8994 changed an empty `since` to mean the last 24 h. The fixture's records are timestamped between 2026-11-16 09:00:00 and 09:00:21 UTC, so they fall outside that window on 2026-12-15. #8994 moved the other affected tests to `replayRunsEver`, but this test was not part of the code its CI tested.
3. **Determinism under the tested conditions.** With Go 1.25.14 and `SR_TEST_MODE=true` on 2026-12-15, the targeted test passed 20 of 20 runs on `1a8d73d94`. It failed every run on `e1e19724c` (0 of 30 passed), on `1fbd975a5` (0 of 30) and on `12de3aa74` (0 of 15). Whole-package runs, in the default order and in three shuffled orders, gave the same result on both CI revisions.
4. **Independence from #9011.** The CI merge commit differs from its base only in eight files in `pkg/dsl`. `pkg/extproc` has no build or test dependency on that package. The same failure occurs in four other CI runs, for [#8581](https://github.com/vllm-project/semantic-router/pull/8581) (twice), [#9014](https://github.com/vllm-project/semantic-router/pull/9014) and [#9017](https://github.com/vllm-project/semantic-router/pull/9017).
5. **Fix.** A one-line, test-only change that requests `replayRunsEver` makes the test pass, as validated locally on macOS (Section 9).

**Recommendation.** No changes to #9011 are indicated to resolve this specific CI failure. The upstream regression should be fixed in a separate change, after which the Router Contracts job of #9011 should be re-run against a base that contains the fix.

## 2 Investigation Environment

### 2.1 Revisions

Table 1. Revisions examined. Short hashes used in this report are the first nine characters.

| Role | Commit | Description |
|---|---|---|
| Test introduced | [`bec5b20ad0b86dab4fd130f6b0aa045bedc26ee3`](https://github.com/vllm-project/semantic-router/commit/bec5b20ad0b86dab4fd130f6b0aa045bedc26ee3) | Merge of #8912, 2026-12-15 11:49:16 UTC |
| Before #8994 | [`1a8d73d94083c0011cad76a4eff4342aaed25dcd`](https://github.com/vllm-project/semantic-router/commit/1a8d73d94083c0011cad76a4eff4342aaed25dcd) | First parent of `e1e19724c`; contains the test, not the 24 h default |
| CI upstream base | [`e1e19724c35e854b1c4e2bc73d0f831c0f7d4857`](https://github.com/vllm-project/semantic-router/commit/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857) | Merge of #8994, 2026-12-15 13:27:55 UTC |
| PR #9011 head | [`0ba5e1e5cb7f6d1c4c0abd9ddfd816ac73cba7c9`](https://github.com/vllm-project/semantic-router/commit/0ba5e1e5cb7f6d1c4c0abd9ddfd816ac73cba7c9) | Parent `5279caf45`, which predates #8912 |
| CI merge commit | `1fbd975a52179cc97dd19426505c7af2a44e7650` | GitHub's merge of `0ba5e1e5c` into `e1e19724c`, checked out by the failed job at 13:52:28 UTC |
| Upstream `main` | [`12de3aa741ae8e90b40cf8bb6afaf5b11bf46580`](https://github.com/vllm-project/semantic-router/commit/12de3aa741ae8e90b40cf8bb6afaf5b11bf46580) | `main` at the time of investigation (merge of [#9003](https://github.com/vllm-project/semantic-router/pull/9003)) |

### 2.2 CI configuration

The values in Table 2 are taken from the log of the failed job, as recorded in `evidence/analysis/ci-configuration.txt`.

Table 2. CI configuration of job 152581869335.

| Item | Value |
|---|---|
| Runner | GitHub-hosted `ubuntu-24.04`; Ubuntu 24.04.5 LTS, image version 20261129.29.1 |
| Go | `go1.25.14 linux/amd64`; `GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`, `GOFLAGS=''` |
| Step environment | `CI=true`, `SR_TEST_MODE=true`, `CI_RUNNER_ENVIRONMENT=github-hosted` |
| Test step | `make test-core-unit`, which runs `tools/ci/run_core_tests.py`, which runs `go test -json -count=1 -timeout=20m -skip '^(...)$'` over 120 packages |
| Skip list | 130 test names; `TestAReplayRunLinksItsRoutingMemory` is not among them |
| Selection note | `Core test selection (shadow): 5 of 120 packages selected`; the failure is reported as outside the selection |

### 2.3 Local reproduction environment

Table 3. Local reproduction environment.

| Item | Value |
|---|---|
| Operating system | macOS 14.2.1 (23C71), x86_64 (Darwin 23.2.0) |
| Go | `go1.25.14 darwin/amd64`, selected with `GOTOOLCHAIN=go1.25.14` |
| Environment | `SR_TEST_MODE=true`, `CGO_ENABLED=1`; `GOFLAGS` unset |
| Isolation | One detached temporary `git worktree` per revision, outside the contributor's working tree; neither that tree nor the published branch of #9011 was modified |
| Date of runs | 2026-12-15 (UTC), the same day as the CI runs |

Local runs differ from CI in three respects. They used `go test -v` rather than `-json`, they selected the test with `-run` for targeted runs, and they used no `-skip` list. None of these differences affects the failing test: the CI skip list does not contain it, and output format does not change test behaviour.

## 3 Incident Timeline

Table 4 gives the sequence of merges and CI runs on 2026-12-15; the PDF also shows it as a timeline figure (Figure 1). Times come from the GitHub API and the CI job logs listed in the last column.

Table 4. Merge sequence and CI runs, 2026-12-15 (UTC).

| Time (UTC) | Event | Evidence |
|---|---|---|
| 11:18:55 | Run [49527905064](https://github.com/vllm-project/semantic-router/actions/runs/49527905064) of #8994, attempt 1, starts. Its workflow uses `refs/pull/8994/merge` = `78c5ac608`, the merge of `037477309` into `c576166e3`. | Attempts API; workflow log |
| 11:27:52 – 11:38:48 | Attempt 1 Router Contracts job [152486337315](https://github.com/vllm-project/semantic-router/actions/runs/49527905064/job/152486337315) checks out `78c5ac6` and succeeds. | Job log |
| — | None of `c576166e3`, `037477309` or `78c5ac608` contains `bec5b20ad` or the file `router_routing_memory_turns_test.go`. | `git merge-base --is-ancestor`; `git cat-file` |
| 11:49:16 | #8912 is merged as `bec5b20ad`, adding the test. | PR metadata |
| 13:01:03 | Attempt 2 starts. Its Resolve Contracts job [152547205502](https://github.com/vllm-project/semantic-router/actions/runs/49527905064/job/152547205502) checks out the same `78c5ac608`; the run concludes `success`. | Attempts API; job log |
| 13:27:55 | #8994 is merged as `e1e19724c`: the first commit that contains both the test and the 24 h default. | PR metadata; ancestry |
| 13:39:34 | Merge-queue run [49551219067](https://github.com/vllm-project/semantic-router/actions/runs/49551219067) for #8581 checks out a merge into `e1e19724c`; the test fails at 13:48:46, the first failure in the collected evidence. | Job log excerpt |
| 13:51:30 | Run [49555678529](https://github.com/vllm-project/semantic-router/actions/runs/49555678529) of #9011 is created. Its Router Contracts job checks out `1fbd975a5` at 13:52:28 and the test fails at 14:00:45. | Run summary; job log |
| 14:11 – 14:28 | Runs [49559104937](https://github.com/vllm-project/semantic-router/actions/runs/49559104937) (#8581, merge queue), [49560531499](https://github.com/vllm-project/semantic-router/actions/runs/49560531499) (#9014) and [49560943897](https://github.com/vllm-project/semantic-router/actions/runs/49560943897) (#9017) on base `dc3768ecb`, a descendant of `e1e19724c`, fail with the same assertion. | Job log excerpts |

The test and the 24 h default were first combined on `main` in `e1e19724c`. No pre-merge CI run covered that combination. The run of #8994 was created before #8912 merged, and its second attempt reused the same merge commit, `78c5ac608`. This describes the order of events only. Whether the repository requires a branch to be re-tested against its current base before merging was not examined.

## 4 Root Cause Analysis

All source excerpts in this section are verbatim, taken from commit `e1e19724c`, with their original line numbers given in each caption.

### 4.1 The failing assertion

#8912 added `TestAReplayRunLinksItsRoutingMemory` (Listing 1). Line 145 requests the runs list without a `since` parameter, and line 146 is the assertion that fails.

Listing 1. [`router_routing_memory_turns_test.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_routing_memory_turns_test.go#L139-L150), lines 139–150.

```go
func TestAReplayRunLinksItsRoutingMemory(t *testing.T) {
	router, _ := newDisplayRunRouter(t)
	var run routerreplay.RunResponse
	require.Equal(t, 200, replayAPIJSON(t, router, "/api/v1/observability/replays/run?session_id=cc-display", &run))
	require.Equal(t, routingMemorySessionRef("cc-display"), run.Run.RoutingMemoryRef)
	var runs routerreplay.RunListResponse
	require.Equal(t, 200, replayAPIJSON(t, router, "/api/v1/observability/replays/runs", &runs))
	require.NotEmpty(t, runs.Data)
	for _, summary := range runs.Data {
		require.Equal(t, routingMemorySessionRef(summary.SessionID), summary.RoutingMemoryRef)
	}
}
```

### 4.2 Historical fixture timestamps

`newDisplayRunRouter` builds a new `OpenAIRouter` with an in-memory Replay store. It records every call at a fixed offset from one instant, 2026-11-16 09:00:00 UTC (Listing 2).

Listing 2. [`router_replay_run_display_test.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_run_display_test.go#L28-L40), lines 28–40.

```go
func newDisplayRunRouter(t *testing.T) (*OpenAIRouter, map[string]string) {
	t.Helper()
	recorder := routerreplay.NewRecorder(store.NewMemoryStore(30, 0))
	recorder.SetCapturePolicy(true, true, 0)
	router := &OpenAIRouter{ReplayStoreShared: true, ReplayRecorder: recorder}
	start := time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC)
	usd := "USD"
	cost := func(value float64) *float64 { return &value }
	tokens := func(value int) *int { return &value }
	claude := &store.AgentIdentity{Harness: store.HarnessClaudeCode}
	completed := func(id string, at int, model string, outcomes []routerreplay.Outcome) routerreplay.RoutingRecord {
		return routerreplay.RoutingRecord{
			ID: id, RequestID: "req-" + id, SessionID: "cc-display", Timestamp: start.Add(time.Duration(at) * time.Second),
```

The records' offsets, defined in lines 61–108 of the same file, range from 0 s to 21 s:

- session `cc-display`: offsets 0 s to 10 s, that is 09:00:00 to 09:00:10 UTC;
- session `connect-check`: one record at 20 s, 09:00:20 UTC;
- session `quota-only`: one record at 21 s, 09:00:21 UTC.

### 4.3 The 24-hour default query window

#8994, which fixes [#8993](https://github.com/vllm-project/semantic-router/issues/8993), added the default window (Listing 3). It also made the runs handler read every list through a scan of that window (Listing 4).

Listing 3. [`router_replay_runs.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_runs.go#L25-L26), lines 25–26.

```go
// replayRunsDefaultWindow is the window the runs list reads without since.
const replayRunsDefaultWindow = 24 * time.Hour
```

Listing 4. [`router_replay_runs.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_runs.go#L56-L70), lines 56–70: the window is applied as `since = now - window`.

```go
	window, err := parseReplayRunsWindow(strings.TrimSpace(values.Get("since")), time.Now())
	if err != nil {
		return r.createErrorResponse(400, err.Error())
	}
	values.Del("since")
	query, err := parseRouterReplayListQuery(values.Encode())
	if err != nil {
		return r.createErrorResponse(400, err.Error())
	}
	key := query.filters.cacheKey() + "|" + window.String()
	list, refreshedAt, err := r.replayRuns.get(ctx, key, func(ctx context.Context) (replayRunList, error) {
		filters := query.filters
		filters.since, filters.hasSession = time.Now().Add(-window), true
		return r.queryRouterReplayRuns(ctx, filters)
	})
```

Listing 5. [`router_replay_runs.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_runs.go#L84-L87), lines 84–87: an empty `since` selects the default window.

```go
func parseReplayRunsWindow(since string, now time.Time) (time.Duration, error) {
	if since == "" {
		return replayRunsDefaultWindow, nil
	}
```

A record is kept only if its timestamp is not before `since` (Listing 6, line 363). Line 360 also requires a session.

Listing 6. [`router_replay_api.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_api.go#L355-L366), lines 360–363 of the record filter.

```go
		!filters.hasSession || record.SessionID != "",
		matchesOptionalTurn(record, filters.turnID),
		matchesOptionalHarness(record, filters.harness),
		filters.since.IsZero() || !record.Timestamp.Before(filters.since),
```

A day-based `since` value is accepted only up to 3650 days (Listing 7). `replayRunsEver` uses exactly that maximum.

Listing 7. [`router_routing_memory_api.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_routing_memory_api.go#L84-L104), lines 93–97: day windows of 1 to 3650 days.

```go
	var window time.Duration
	if days, ok := strings.CutSuffix(since, "d"); ok {
		if n, err := strconv.Atoi(days); err == nil && n > 0 && n <= 3650 {
			window = time.Duration(n) * 24 * time.Hour
		}
```

### 4.4 Inferred time-window boundary

The following boundary is *inferred from reading the code* at `e1e19724c`. It was not tested at or near the instants it predicts.

Let t₀ = 2026-11-16 09:00:00 UTC, and let record *i* carry the timestamp t₀ + δᵢ with δᵢ ∈ [0 s, 21 s]. A scan started at time tₛ with window W sets *since* = tₛ − W (Listing 4, line 68), and keeps record *i* when

    (1)   t₀ + δᵢ  ≥  tₛ − W

The runs list is therefore non-empty exactly when

    (2)   tₛ  ≤  t₀ + max δᵢ + W  =  t₀ + 21 s + W

- With the default W = 24 h, every record is kept while tₛ ≤ 2026-11-17 09:00:00 UTC. Only the later records are kept until 09:00:21 UTC, and the list is empty for any scan after 2026-11-17 09:00:21 UTC.
- With W = 3650 days (`replayRunsEver`), the list stays non-empty for scans up to 2036-11-13 09:00:21 UTC.

*Observed*: every local and CI run in this report took place on 2026-12-15, when the fixture was about 29 days old. All of them failed on revisions with the 24 h default and the bare request, which agrees with (2). The result does not support a claim about other dates beyond this inference.

### 4.5 Why the two changes were not tested together

#8994 anticipated the problem for the tests that existed on its base. It introduced the helper in Listing 8 and moved the bare-endpoint callers that read older fixtures to it. These are `router_replay_read_cache_test.go`, `router_replay_run_display_test.go` (the same fixture, in `TestReplayRunShowsWhatHappened`), `router_replay_run_tools_test.go`, `router_replay_tool_events_test.go` and `router_replay_runs_test.go`.

Listing 8. [`router_replay_runs_test.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_runs_test.go#L143-L144), lines 143–144.

```go
// replayRunsEver lists the runs of fixtures older than the default window.
const replayRunsEver = routerReplayRunsPath + "?since=3650d"
```

`TestAReplayRunLinksItsRoutingMemory` was not in the tree that the CI of #8994 tested, `78c5ac608` (Section 3). It arrived on `main` when #8912 merged, after that run had started. At `e1e19724c` and at `12de3aa74`, line 145 of this test is the only request to the bare runs endpoint in the `pkg/extproc` tests (`evidence/analysis/bare-runs-endpoint-usage.txt`). Neither the test file nor `router_replay_runs.go` changed between those two commits.

### 4.6 Why asynchronous caching and test order do not explain the failure

#8994 serves each window's list from its last finished scan and refreshes it in the background. That raises the question whether the empty list is a timing artefact. The code and the measurements both indicate it is not:

- **No state shared between tests.** The scan cache is a field of each `OpenAIRouter` (Listing 9, line 133). `newDisplayRunRouter` creates a new router for every test (Listing 2, line 32).
- **The first read waits for a finished scan.** `get` returns a cached value only once a scan has finished (Listing 10, lines 52–56). Otherwise it waits for the running scan (lines 57–64). The test's first request therefore receives a completed scan of the window.
- **The empty list follows from the filter.** Under (1), no record of the fixture can be kept with W = 24 h on 2026-12-15, however the scan is scheduled.
- **Measurements.** The targeted test failed in all 75 runs on affected revisions, including runs of the test alone with `-run`. Whole-package runs in the default order and with three shuffle seeds failed in the same way on both CI revisions (Section 6).

Listing 9. [`router.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router.go#L128-L134), lines 129–133: the scan cache is per router.

```go
	// replayAggregates keeps this generation's recent answers to the replay
	// aggregate, which scans the whole history, and replayRuns its last scan
	// of each window the runs list reads.
	replayAggregates replayReadCache[routerReplayAggregateResponse]
	replayRuns       replayWindowScans[replayRunList]
```

Listing 10. [`router_replay_window_scans.go`](https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_window_scans.go#L40-L70), lines 43–64: the first read of a window waits for its scan.

```go
func (s *replayWindowScans[V]) get(ctx context.Context, key string, scan func(context.Context) (V, error)) (V, time.Time, error) {
	s.mu.Lock()
	now := time.Now()
	entry := s.entry(key, now)
	entry.readAt = now
	if entry.refreshing == nil && (entry.finished.IsZero() || now.Sub(entry.finished) >= replayWindowScanTTL) {
		entry.refreshing = make(chan struct{})
		go s.refresh(context.WithoutCancel(ctx), entry, scan)
	}
	if !entry.finished.IsZero() {
		value, finished := entry.value, entry.finished
		s.mu.Unlock()
		return value, finished, nil
	}
	refreshing := entry.refreshing
	s.mu.Unlock()
	var zero V
	select {
	case <-refreshing:
	case <-ctx.Done():
		return zero, time.Time{}, ctx.Err()
	}
```

## 5 Reproduction Methodology

**Isolation.** Each revision was checked out in its own detached temporary `git worktree`, outside the contributor's working tree. Commands ran from `src/semantic-router` with `GOTOOLCHAIN=go1.25.14`, `SR_TEST_MODE=true` and `CGO_ENABLED=1`. Appendix A lists the exact commands.

**Controlled comparison.** The revisions in Table 5 isolate the two upstream changes and the contribution of #9011. `1a8d73d94` and `e1e19724c` differ by the merge of #8994. `e1e19724c` and `1fbd975a5` differ only by the eight `pkg/dsl` files of #9011 (`git diff --stat`: 312 insertions, 39 deletions).

Table 5. Revision matrix.

| Revision | Test of #8912 | 24 h default of #8994 | Bare request on line 145 | Fix applied |
|---|---|---|---|---|
| `1a8d73d94`, before #8994 | yes | no | yes | no |
| `e1e19724c`, CI base | yes | yes | yes | no |
| `1fbd975a5`, CI merge commit | yes | yes | yes | no |
| `12de3aa74`, upstream `main` | yes | yes | yes | no |
| `e1e19724c` + fix | yes | yes | no | yes |
| `12de3aa74` + fix | yes | yes | no | yes |
| `0ba5e1e5c`, PR head alone | no (file absent) | no | — | — |

**Repeated targeted tests.** The test was run alone with `go test -count=N -run '^TestAReplayRunLinksItsRoutingMemory$' -v ./pkg/extproc`. Two independent series were recorded on 2026-12-15, at different times, with the same toolchain and environment:

- Series A (files `A1` to `A5`) used N = 10 for every revision.
- Series B used N = 10 before #8994, N = 20 on the CI base and CI merge commit, and N = 5 on `main`.

Series A also started a run on the PR head `0ba5e1e5c` alone (`A5`). It was stopped before producing a result. That revision predates #8912 and does not contain the test file.

**Whole-package tests and shuffled order.** To rule out effects of test order and shared state, the whole package was run on the CI base and on the CI merge commit. The command was `go test -count=1 -timeout=20m -v ./pkg/extproc`, in the default order and with `-shuffle=1`, `-shuffle=42` and `-shuffle=1734270000`.

**Fix verification.** The patch in Section 9 was applied in separate worktrees of `e1e19724c` and `12de3aa74`. On each, the targeted test was run with N = 20, followed by the related tests (`-run 'RoutingMemory|ReplayRun|ReplayRuns'`) and `go vet ./pkg/extproc`. On `12de3aa74`, `git apply --check` and `gofmt -l` were also run.

## 6 Experimental Results

### 6.1 Failure output

The local failure on the unmodified CI base (Listing 11) and the CI failure (Listing 12) report the same assertion, line and message. In the local output, the absolute worktree path is redacted as `<worktree:base>` (Section 10.3).

Listing 11. Local run on `e1e19724c` (`evidence/local-runs/targeted_base.txt`).

```text
$ go test -count=1 -run '^TestAReplayRunLinksItsRoutingMemory$' -v ./pkg/extproc
=== RUN   TestAReplayRunLinksItsRoutingMemory
    router_routing_memory_turns_test.go:146: 
        	Error Trace:	<worktree:base>/src/semantic-router/pkg/extproc/router_routing_memory_turns_test.go:146
        	Error:      	Should NOT be empty, but was []
        	Test:       	TestAReplayRunLinksItsRoutingMemory
--- FAIL: TestAReplayRunLinksItsRoutingMemory (0.00s)
FAIL
FAIL	github.com/vllm-project/semantic-router/src/semantic-router/pkg/extproc	4.397s
FAIL
EXIT_STATUS=1
```

Listing 12. CI job 152581869335, log lines 1062–1069, with the job, step and timestamp prefixes removed.

```text
=== RUN   TestAReplayRunLinksItsRoutingMemory
    router_routing_memory_turns_test.go:146: 
        	Error Trace:	/home/runner/work/semantic-router/semantic-router/src/semantic-router/pkg/extproc/router_routing_memory_turns_test.go:146
        	Error:      	Should NOT be empty, but was []
        	Test:       	TestAReplayRunLinksItsRoutingMemory
--- FAIL: TestAReplayRunLinksItsRoutingMemory (0.00s)
FAIL
FAIL	github.com/vllm-project/semantic-router/src/semantic-router/pkg/extproc	122.752s
```

### 6.2 Repeated targeted tests

Table 6 preserves every recorded result. Each failure is the assertion on line 146.

Table 6. Targeted runs of `TestAReplayRunLinksItsRoutingMemory`.

| Revision | Series A (N = 10) | Series B | Passes / runs |
|---|---|---|---|
| `1a8d73d94`, before #8994 | 10 PASS, 0 FAIL; exit 0 | 10 PASS, 0 FAIL; exit 0 (N = 10) | **20 / 20** |
| `e1e19724c`, CI base | 0 PASS, 10 FAIL; exit 1 | 0 PASS, 20 FAIL (N = 20) | **0 / 30** |
| `1fbd975a5`, CI merge commit | 0 PASS, 10 FAIL; exit 1 | 0 PASS, 20 FAIL (N = 20) | **0 / 30** |
| `12de3aa74`, upstream `main` | 0 PASS, 10 FAIL; exit 1 | 0 PASS, 5 FAIL; exit 1 (N = 5) | **0 / 15** |

In addition, single runs (N = 1) on `e1e19724c` and `1fbd975a5` failed with exit status 1 (package times 4.397 s and 6.193 s).

### 6.3 Whole package and test order

Table 7 lists the result of each whole-package run; every run exited with status 1. In every run exactly two tests failed: `TestAReplayRunLinksItsRoutingMemory` and `TestFallbackHTTPDispatchTrustsTheBackendCA`.

Table 7. Whole-package runs of `./pkg/extproc`.

| Order | `e1e19724c` (CI base) | `1fbd975a5` (CI merge commit) |
|---|---|---|
| Default | FAIL: the two tests (372.0 s) | FAIL: the same two tests (224.3 s) |
| `-shuffle=1` | FAIL: the same two tests | FAIL: the same two tests |
| `-shuffle=42` | FAIL: the same two tests | FAIL: the same two tests |
| `-shuffle=1734270000` | FAIL: the same two tests | FAIL: the same two tests |

In every order the failing set is identical on both revisions. `TestFallbackHTTPDispatchTrustsTheBackendCA/system_roots` is a macOS-specific failure. It expects `x509.UnknownAuthorityError`, but the macOS platform verifier returns `tls.CertificateVerificationError`. It does not fail in the Linux CI job and is outside the scope of this report.

### 6.4 Proposed fix

Table 8. Verification of the proposed fix (local, macOS).

| Revision | Check | Result |
|---|---|---|
| `e1e19724c` | Targeted test, N = 20 | 20 PASS, 0 FAIL; exit 0 |
| `e1e19724c` | `-run 'RoutingMemory\|ReplayRun\|ReplayRuns' -v` | 33 PASS, 0 FAIL; exit 0 |
| `e1e19724c` | `go vet ./pkg/extproc` | exit 0 |
| `12de3aa74` | `git apply --check`, then `git apply` | exit 0, exit 0 |
| `12de3aa74` | Targeted test, N = 20 | 20 PASS, 0 FAIL; exit 0 |
| `12de3aa74` | `-run 'RoutingMemory\|ReplayRun\|ReplayRuns' -v` | 33 PASS, 0 FAIL; exit 0 |
| `12de3aa74` | `gofmt -l` on the changed file; `go vet ./pkg/extproc` | no file listed; exit 0 |

`gofmt` was recorded on `12de3aa74` only; the patched file is identical on both revisions.

## 7 Dependency Analysis

The eight files changed by #9011 are all in package `src/semantic-router/pkg/dsl`. They are `ast.go`, `ast_json.go`, `compiler_routes.go`, `decompiler_convert.go`, `decompiler_decisions.go` and `parser.go`, and the tests `model_ref_reasoning_description_test.go` and `reference_config_roundtrip_test.go`.

Listing 13 shows the dependency queries. They were run on the CI merge commit `1fbd975a5` with Go 1.25.14 (`evidence/analysis/dependency-analysis.txt`).

Listing 13. Build and test dependencies of `pkg/extproc` at `1fbd975a5`.

```text
$ go list -deps -test ./pkg/extproc | grep -c .
770
$ go list -deps -test ./pkg/extproc | grep '/pkg/dsl'
(no output; grep exit status 1 = no match)
$ go list -f '{{.ImportPath}}: {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}' ./pkg/extproc \
    | tr ' ' '\n' | grep -c '/pkg/dsl'
0
```

- The first two queries list the 770 packages that the `pkg/extproc` test build depends on, directly or transitively, including test-only imports. None of them is `pkg/dsl`.
- The third query finds no direct import of `pkg/dsl` in the package's imports, test imports or external test imports.
- Within the router module, the only packages whose build or test dependencies include `pkg/dsl` are `pkg/dsl` itself, `pkg/dsl/editor` and `pkg/nlgen`.

The `pkg/extproc` test binary therefore compiles no code from the files that #9011 changes. The failing test also reads no DSL source or configuration file, because its fixture is built in memory by `newDisplayRunRouter`. The CI's own change-based selection agrees: it reports the failure as outside the five packages it selected for this change (Table 2).

## 8 Cross-PR CI Evidence

The same failure, at `router_routing_memory_turns_test.go:146` with `Should NOT be empty, but was []` under `go1.25.14 linux/amd64`, appears in each run of Table 9. Each entry was checked in its own job log.

Table 9. CI runs with the same failure. Times are UTC on 2026-12-15.

| Run | Job | Subject | Tested merge (checked-out commit) | Checkout / failure |
|---|---|---|---|---|
| [49555678529](https://github.com/vllm-project/semantic-router/actions/runs/49555678529) | [152581869335](https://github.com/vllm-project/semantic-router/actions/runs/49555678529/job/152581869335) | PR #9011 | `0ba5e1e5c` into `e1e19724c` (`1fbd975`) | 13:52:28 / 14:00:45 |
| [49551219067](https://github.com/vllm-project/semantic-router/actions/runs/49551219067) | [152569036895](https://github.com/vllm-project/semantic-router/actions/runs/49551219067/job/152569036895) | Merge queue, #8581 | `ea05be814` into `e1e19724c` (`a5f05a2`) | 13:39:34 / 13:48:46 |
| [49559104937](https://github.com/vllm-project/semantic-router/actions/runs/49559104937) | [152593950742](https://github.com/vllm-project/semantic-router/actions/runs/49559104937/job/152593950742) | Merge queue, #8581 | `905e058a7` into `dc3768ecb` (`545f749`) | 14:11:30 / 14:19:48 |
| [49560943897](https://github.com/vllm-project/semantic-router/actions/runs/49560943897) | [152600655370](https://github.com/vllm-project/semantic-router/actions/runs/49560943897/job/152600655370) | PR #9017 | `4f32ed191` into `dc3768ecb` (`c7d2a3c`) | 14:18:56 / 14:27:01 |
| [49560531499](https://github.com/vllm-project/semantic-router/actions/runs/49560531499) | [152599177935](https://github.com/vllm-project/semantic-router/actions/runs/49560531499/job/152599177935) | PR #9014 | `dc1d0b375` into `dc3768ecb` (`193fda7`) | 14:16:26 / 14:27:53 |

`dc3768ecb` is a later `main` commit that contains `e1e19724c` and is itself contained in `12de3aa74`. None of these pull requests touches `pkg/dsl`, `router_routing_memory_turns_test.go` or the Replay runs code. Their changed files, from `gh pr view --json files`, are:

- #8581: one jailbreak input test in `pkg/extproc`;
- #9017: Chat response text-block handling in `pkg/protocolcodec`, and a cache test in `pkg/extproc`;
- #9014: `config_source` validation in `pkg/config` and `pkg/apiserver`.

Run [49553715030](https://github.com/vllm-project/semantic-router/actions/runs/49553715030) concluded `success`, but its Router Contracts job did not run, so it is not evidence either way. At the time of investigation, a GitHub search for `TestAReplayRunLinksItsRoutingMemory` found no open issue or pull request about the failure. The only match was #8912, which introduced the test.

## 9 Proposed Upstream Fix

The smallest change that resolves the regression replaces the bare endpoint on line 145 with the helper `replayRunsEver`, which #8994 introduced. Listing 14 is the exact content of `Proposed-Upstream-Fix.patch`. It was validated on `12de3aa74`, and the same edit was validated on `e1e19724c` (Table 8). The patch targets upstream `main`, not the branch of #9011: that branch does not contain the test file.

Listing 14. `Proposed-Upstream-Fix.patch` (`git diff --full-index`, against `12de3aa74`).

```diff
diff --git a/src/semantic-router/pkg/extproc/router_routing_memory_turns_test.go b/src/semantic-router/pkg/extproc/router_routing_memory_turns_test.go
index ee64b61d72e7ade768d3007c1934479af65a4cc8..e858357e26978cb8e5d9c37e2ca5778bcdcb2072 100644
--- a/src/semantic-router/pkg/extproc/router_routing_memory_turns_test.go
+++ b/src/semantic-router/pkg/extproc/router_routing_memory_turns_test.go
@@ -142,7 +142,7 @@ func TestAReplayRunLinksItsRoutingMemory(t *testing.T) {
 	require.Equal(t, 200, replayAPIJSON(t, router, "/api/v1/observability/replays/run?session_id=cc-display", &run))
 	require.Equal(t, routingMemorySessionRef("cc-display"), run.Run.RoutingMemoryRef)
 	var runs routerreplay.RunListResponse
-	require.Equal(t, 200, replayAPIJSON(t, router, "/api/v1/observability/replays/runs", &runs))
+	require.Equal(t, 200, replayAPIJSON(t, router, replayRunsEver, &runs))
 	require.NotEmpty(t, runs.Data)
 	for _, summary := range runs.Data {
 		require.Equal(t, routingMemorySessionRef(summary.SessionID), summary.RoutingMemoryRef)
```

**Why the change is correct.**

- **Test intent preserved.** The test still lists the runs of the fixture and checks every summary. The list must still be non-empty, and every summary must still carry `routingMemorySessionRef(summary.SessionID)`. No assertion is removed, relaxed or skipped.
- **Established adaptation.** It is the adaptation #8994 applied to every other test that lists runs of older fixtures. `TestReplayRunShowsWhatHappened` already reads the same `newDisplayRunRouter` fixture through `replayRunsEver`.
- **Production behaviour unchanged.** `replayRunsEver` is `routerReplayRunsPath + "?since=3650d"`, an explicit 3650-day query window and the largest day window the parser accepts (Listing 7). Production code, fixtures and the 24 h default are not changed. The test now states its window explicitly, as #8994 intends clients to do.

**Remaining time dependence.** Like the other tests that use `replayRunsEver`, the fixed test still depends on the clock. By the inference of Section 4.4, it would keep a non-empty list for scans up to 2036-11-13 09:00:21 UTC. This horizon was not tested.

**Alternatives not recommended.**

- Moving the fixture to `time.Now()` would change a fixture that other tests use to assert exact times.
- Skipping the test, or deleting the list assertion, would remove the coverage that #8912 added.

## 10 Verification and Limitations

### 10.1 Completed and not executed

**Completed** (all local, on macOS)

- Targeted test on four unmodified revisions, 95 runs in total (Table 6), plus two single runs.
- Whole `pkg/extproc` package on the CI base and CI merge commit, in the default and three shuffled orders.
- Dependency queries with `go list` at `1fbd975a5`.
- Proposed fix: targeted test, 20 runs, and 33 related tests on `e1e19724c` and `12de3aa74`; `go vet` on both; `git apply --check` and `gofmt -l` on `12de3aa74`.
- Five CI job logs checked for the same failure (Table 9).

**Not executed**

- The whole `pkg/extproc` package with the fix applied.
- `make test-core-unit` or `make check`, with or without the fix.
- `golangci-lint` on the fix.
- Any run on Linux, in CI or locally. The proposed fix has *not* passed Linux CI.
- The targeted test on the PR head `0ba5e1e5c` alone (run `A5` was stopped; the test file does not exist there).
- Any test at or near the inferred window boundaries.

### 10.2 Limitations

- **Platform.** Local runs used macOS 14.2.1 on x86_64, not Linux. The failure mechanism compares `time.Now()` with fixed fixture timestamps, which does not depend on the platform. The Linux CI logs show the same failure.
- **Inferred boundaries.** The window boundaries in Section 4.4 are derived from the code. The results establish the failure only for the dates on which it was observed, 2026-12-15.
- **Merge process.** Whether repository settings or the merge process require re-testing against the current base was not examined.
- **Unrelated local failure.** `TestFallbackHTTPDispatchTrustsTheBackendCA/system_roots` fails on macOS on both CI revisions and was not investigated further.
- **CI options.** Local runs did not use the CI's `-json` output or `-skip` list; the skip list does not contain the failing test.

### 10.3 Evidence provenance and redactions

The evidence files fall into three classes (Appendix B lists each file):

1. **Unmodified originals.** The three full CI job logs (`gh run view --log` format) and the JSON metadata returned by the GitHub API, as downloaded. `01-merge-order-8912-8994.txt` is also unmodified; it contains no local paths.
2. **Redacted copies.** Some local outputs originally contained absolute paths of temporary directories. In those files the paths are replaced by placeholders: `<worktree:NAME>` for a worktree root, `<tmp>` for the temporary directory, `<gobuild>` for the Go build cache, and `~` for the home directory.
   - `A1` to `A5` were redacted in place after they were written. Their result lines (`--- PASS`, `--- FAIL` and `EXIT_STATUS`) were counted before and after the redaction, and the counts were unchanged.
   - `targeted_base.txt`, `targeted_merge.txt` and the eight package logs in `pkg-extproc-raw/` were redacted as they were copied from the raw outputs.

   No result, test name, timing or exit status was altered. The unredacted originals are not part of this bundle.
3. **Derived files.** Excerpts and condensed summaries, written without local paths. These are the CI log excerpts `run-<id>-excerpt.txt`, with log prefixes stripped, and the counted summaries of repeated runs (`pre8994.txt`, `repeat20.txt`, the two fix-verification files and the package-run summary). They also include the source excerpts and diff, and the analysis files. `commit-timeline.txt` also has GitHub CLI hint lines removed.

Original project identifiers are kept unchanged, including test names and CI job names. For example, the package logs contain subtest names that refer to an AI coding tool's harness, which are part of the project's test suite.

**Report production.** This edition is typeset from LaTeX sources based on the NorLab technical report template [26, 27], under its MIT License. `BUILD.md` in the bundle describes the build.

### 10.4 Evidence file count

The bundle's `evidence/` directory holds 40 files, identical to `evidence/` of the original investigation directory (checked with `diff -r`). An earlier summary gave 44 files for `evidence/`. That figure was the total of the original investigation directory, which also holds the four top-level deliverables. These are the Markdown report, the first PDF, the maintainer comment and the patch, and 40 + 4 = 44. No evidence file was added or removed.

## 11 Conclusion and Recommended Action

The Router Contracts failure of #9011 is reproduced on the unmodified upstream base and on `main`. It is absent immediately before #8994, and it is explained by the combination of the test from #8912 with the 24 h default window from #8994. Under the tested conditions it is deterministic. The code changed by #9011 is not part of the `pkg/extproc` test build, and unrelated pull requests fail in the same way.

1. **#9011.** No changes to #9011, and in particular no DSL changes, are indicated to resolve this specific CI failure.
2. **Upstream fix.** Resolve the regression separately from #9011, with the one-line test change of Section 9. A maintainer can apply it, or it can be submitted as its own `[Test]` pull request. It should then be confirmed in Linux CI, which this report could not do.
3. **Re-run.** Once the fix is on `main`, re-run the Router Contracts job of #9011 against an updated base. The other checks of #9011 (Source Quality, Security, Dashboard) passed.

Appendix C contains a comment for the pull request that summarises these points.

## Appendix A Reproduction Commands

These are the commands used, run from a clone of `vllm-project/semantic-router` with the revisions of Table 1 fetched. Directory names are examples. `1fbd975a5` is GitHub's merge commit for #9011, fetched from `refs/pull/9011/merge` at the time of investigation. That ref moves when the base branch changes. If the commit can no longer be fetched, merging `0ba5e1e5c` into `e1e19724c` locally should produce the same tree, but a different commit hash.

Listing 15. Reproducing the failure, the controls and the fix.

```bash
# One detached worktree per revision, outside the working tree
git fetch origin pull/9011/merge
git worktree add --detach ../wt-pre8994 1a8d73d94083c0011cad76a4eff4342aaed25dcd
git worktree add --detach ../wt-base    e1e19724c35e854b1c4e2bc73d0f831c0f7d4857
git worktree add --detach ../wt-merge   1fbd975a52179cc97dd19426505c7af2a44e7650
git worktree add --detach ../wt-main    12de3aa741ae8e90b40cf8bb6afaf5b11bf46580

export GOTOOLCHAIN=go1.25.14 SR_TEST_MODE=true CGO_ENABLED=1
cd ../wt-base/src/semantic-router

# Targeted test: single run and repeated runs
go test -count=1  -run '^TestAReplayRunLinksItsRoutingMemory$' -v ./pkg/extproc
go test -count=20 -run '^TestAReplayRunLinksItsRoutingMemory$' -v ./pkg/extproc

# Whole package, default and shuffled order
go test -count=1 -timeout=20m -v ./pkg/extproc
go test -count=1 -timeout=20m -v -shuffle=1          ./pkg/extproc
go test -count=1 -timeout=20m -v -shuffle=42         ./pkg/extproc
go test -count=1 -timeout=20m -v -shuffle=1734270000 ./pkg/extproc

# Dependencies (run in ../wt-merge/src/semantic-router)
go list -deps -test ./pkg/extproc | grep -c .
go list -deps -test ./pkg/extproc | grep '/pkg/dsl'
go list -f '{{.ImportPath}}: {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}' ./pkg/extproc \
  | tr ' ' '\n' | grep -c '/pkg/dsl'

# Proposed fix (run in ../wt-main; the patch paths start at the repository root)
cd ../../../wt-main
git apply --check /path/to/Proposed-Upstream-Fix.patch
git apply /path/to/Proposed-Upstream-Fix.patch
cd src/semantic-router
go test -count=20 -run '^TestAReplayRunLinksItsRoutingMemory$' -v ./pkg/extproc
go test -count=1 -run 'RoutingMemory|ReplayRun|ReplayRuns' -v ./pkg/extproc
gofmt -l pkg/extproc/router_routing_memory_turns_test.go
go vet ./pkg/extproc

# Clean-up
cd ../../.. && for w in wt-pre8994 wt-base wt-merge wt-main; do git -C semantic-router worktree remove --force ../$w; done
```

The pass and fail counts in Section 6 were taken by counting the `--- PASS` and `--- FAIL` lines of the `-v` output for the targeted test.

## Appendix B Evidence Index

Paths are relative to `evidence/` in the bundle. The provenance classes are defined in Section 10.3. Of the 40 files, 10 are unmodified originals, 15 are redacted copies and 15 are derived files.

Table 10. Evidence files.

| Path | Provenance | Content |
|---|---|---|
| `analysis/01-merge-order-8912-8994.txt` | Unmodified | Merge order of #8912 and #8994, run attempts of #8994, ancestry of the commits tested |
| `analysis/bare-runs-endpoint-usage.txt` | Derived | `git grep` for the bare runs endpoint and `replayRunsEver` at `e1e19724c` and `12de3aa74` |
| `analysis/ci-configuration.txt` | Derived | Runner, Go environment, test command and the 130-entry skip list of the failed job |
| `analysis/commit-timeline.txt` | Derived | Commits, ancestry checks, merge times, #8994 run attempts; GitHub CLI hint lines removed |
| `analysis/dependency-analysis.txt` | Derived | `go list` dependency queries at `1fbd975a5` |
| `ci-logs/pr-8912-metadata.json` | Unmodified | Pull request metadata (GitHub API) |
| `ci-logs/pr-8994-metadata.json` | Unmodified | Pull request metadata (GitHub API) |
| `ci-logs/pr-9011-metadata.json` | Unmodified | Pull request metadata (GitHub API) |
| `ci-logs/pr8994-head-runs.json` | Unmodified | CI runs of the #8994 head commit (GitHub API) |
| `ci-logs/pr8994-run49527905064-attempt1-job152486337315-router-contracts.log` | Unmodified | Full log, #8994 attempt 1, Router Contracts job |
| `ci-logs/pr8994-run49527905064-attempt2-job152547205502-resolve-contracts.log` | Unmodified | Full log, #8994 attempt 2, Resolve Contracts job |
| `ci-logs/pr9011-run49555678529-job152581869335-router-contracts.log` | Unmodified | Full log of the failed #9011 job |
| `ci-logs/run-49551219067-excerpt.txt` | Derived | Checkout, Go version and failing test of the run |
| `ci-logs/run-49555678529-summary.json` | Unmodified | Run summary of the failed #9011 run (GitHub API) |
| `ci-logs/run-49559104937-excerpt.txt` | Derived | Checkout, Go version and failing test of the run |
| `ci-logs/run-49560531499-excerpt.txt` | Derived | Checkout, Go version and failing test of the run |
| `ci-logs/run-49560943897-excerpt.txt` | Derived | Checkout, Go version and failing test of the run |
| `local-runs/A1-pre8994-1a8d73d94-x10.txt` | Redacted copy | Series A, `1a8d73d94`, N = 10: 10 PASS |
| `local-runs/A2-base-e1e19724c-x10.txt` | Redacted copy | Series A, `e1e19724c`, N = 10: 10 FAIL |
| `local-runs/A3-merge-1fbd975a5-x10.txt` | Redacted copy | Series A, `1fbd975a5`, N = 10: 10 FAIL |
| `local-runs/A4-main-12de3aa74-x10.txt` | Redacted copy | Series A, `12de3aa74`, N = 10: 10 FAIL |
| `local-runs/A5-prhead-0ba5e1e5c-x10.txt` | Redacted copy | Series A, PR head alone: stopped, no result |
| `local-runs/ci-base-e1e19724c-with-fix.txt` | Derived | Fix verification on `e1e19724c` |
| `local-runs/main-12de3aa74-before-and-after-fix.txt` | Derived | `12de3aa74` before (Series B, N = 5) and after the fix |
| `local-runs/pkg-extproc-package-and-shuffle-summary.txt` | Derived | Summary of the eight whole-package runs |
| `local-runs/pkg-extproc-raw/pkg-extproc-base-pkg.log.gz` | Redacted copy | Complete `-v` output, whole package, `e1e19724c`, default order (gzip) |
| `local-runs/pkg-extproc-raw/pkg-extproc-base-shuffle-1.log.gz` | Redacted copy | Complete `-v` output, whole package, `e1e19724c`, -shuffle=1 (gzip) |
| `local-runs/pkg-extproc-raw/pkg-extproc-base-shuffle-1734270000.log.gz` | Redacted copy | Complete `-v` output, whole package, `e1e19724c`, -shuffle=1734270000 (gzip) |
| `local-runs/pkg-extproc-raw/pkg-extproc-base-shuffle-42.log.gz` | Redacted copy | Complete `-v` output, whole package, `e1e19724c`, -shuffle=42 (gzip) |
| `local-runs/pkg-extproc-raw/pkg-extproc-merge-pkg.log.gz` | Redacted copy | Complete `-v` output, whole package, `1fbd975a5`, default order (gzip) |
| `local-runs/pkg-extproc-raw/pkg-extproc-merge-shuffle-1.log.gz` | Redacted copy | Complete `-v` output, whole package, `1fbd975a5`, -shuffle=1 (gzip) |
| `local-runs/pkg-extproc-raw/pkg-extproc-merge-shuffle-1734270000.log.gz` | Redacted copy | Complete `-v` output, whole package, `1fbd975a5`, -shuffle=1734270000 (gzip) |
| `local-runs/pkg-extproc-raw/pkg-extproc-merge-shuffle-42.log.gz` | Redacted copy | Complete `-v` output, whole package, `1fbd975a5`, -shuffle=42 (gzip) |
| `local-runs/pre8994.txt` | Derived | Series B, `1a8d73d94`, N = 10 |
| `local-runs/proposed-fix-as-validated-on-12de3aa74.diff` | Unmodified | The validated patch, byte-identical to `Proposed-Upstream-Fix.patch` |
| `local-runs/repeat20.txt` | Derived | Series B, `e1e19724c` and `1fbd975a5`, N = 20 |
| `local-runs/targeted_base.txt` | Redacted copy | Series B, `e1e19724c`, N = 1 |
| `local-runs/targeted_merge.txt` | Redacted copy | Series B, `1fbd975a5`, N = 1 |
| `source/pr8994-e1e19724c-runs-list-and-test-updates.diff` | Derived | #8994 commit message, runs-list change and its test updates |
| `source/source-excerpts-e1e19724c.txt` | Derived | Numbered source excerpts with permalinks |

## Appendix C Proposed Maintainer Comment

The following GitHub comment, in Markdown, is intended for #9011. It is also provided as `Maintainer-Comment.txt`. It has not been posted.

Listing 16. `Maintainer-Comment.txt`.

```markdown
The Router Contracts failure on this PR does not appear to be caused by its changes. `TestAReplayRunLinksItsRoutingMemory` (`pkg/extproc/router_routing_memory_turns_test.go:146`) also fails on `main` from e1e19724c (#8994) onward, deterministically under the conditions I tested.

- PR #8912 added the test. It reads the runs list through the bare `/api/v1/observability/replays/runs` endpoint, using the `newDisplayRunRouter` fixture, whose records are timestamped 2026-11-16 09:00:00 to 09:00:21 UTC.
- PR #8994 made that endpoint default to a 24-hour window and moved the other tests with older fixtures to `replayRunsEver` (`?since=3650d`, an explicit 3650-day window). Its CI ran on a merge commit created before #8912 merged (78c5ac608 = 037477309 into c576166e3), so the two changes were first combined on `main`.

Local results (macOS, Go 1.25.14, `SR_TEST_MODE=true`, targeted test only):

- 1a8d73d94 (just before #8994): 20/20 pass
- e1e19724c (this PR's CI base, unmodified): 0/30 pass
- 1fbd975a5 (this PR's CI merge commit): 0/30 pass
- 12de3aa74 (`main` at the time): 0/15 pass

`pkg/extproc` has no build or test dependency on `pkg/dsl` (`go list -deps -test ./pkg/extproc`), which is the only package this PR changes. The same failure appears in runs 49551219067 and 49559104937 (merge queue, #8581), 49560943897 (#9017) and 49560531499 (#9014).

A one-line, test-only fix is to request `replayRunsEver` on line 145, as #8994 did for the other tests. Locally on macOS it makes the test pass 20/20 on both e1e19724c and 12de3aa74, and the RoutingMemory/ReplayRun tests in `pkg/extproc` pass 33/33; it has not been run in Linux CI. I can open it as a separate `[Test]` PR if that helps. Could this PR's Router Contracts job be re-run once a fix is on `main`?
```

## References

1. “[Bug] Preserve modelRef reasoning_description during DSL round trips,” vllm-project/semantic-router, pull request #9011. <https://github.com/vllm-project/semantic-router/pull/9011>
2. “[Feature] Routing-memory API: each session's client protocol, each turn's failover, held tool requests and unscored reason, and the runs' routing_memory_ref,” vllm-project/semantic-router, pull request #8912, merged as bec5b20ad. <https://github.com/vllm-project/semantic-router/pull/8912>
3. “[Bug] Replay runs list: serve the last finished scan, refresh it in the background, and default to the last 24 h,” vllm-project/semantic-router, pull request #8994, merged as e1e19724c. <https://github.com/vllm-project/semantic-router/pull/8994>
4. “Pull Request run 49555678529, job 152581869335: CI / Tests / Components / Router / Router Contracts,” GitHub Actions, vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/actions/runs/49555678529/job/152581869335>
5. “Commit bec5b20ad0b86dab4fd130f6b0aa045bedc26ee3 (merge of #8912),” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/commit/bec5b20ad0b86dab4fd130f6b0aa045bedc26ee3>
6. “Commit 1a8d73d94083c0011cad76a4eff4342aaed25dcd (first parent of e1e19724c),” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/commit/1a8d73d94083c0011cad76a4eff4342aaed25dcd>
7. “Commit e1e19724c35e854b1c4e2bc73d0f831c0f7d4857 (merge of #8994),” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/commit/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857>
8. “Commit 12de3aa741ae8e90b40cf8bb6afaf5b11bf46580 (main at the time of investigation),” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/commit/12de3aa741ae8e90b40cf8bb6afaf5b11bf46580>
9. “Run 49527905064 of pull request #8994 (attempts 1 and 2),” GitHub Actions, vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/actions/runs/49527905064>
10. “router_routing_memory_turns_test.go, lines 139–150, at e1e19724c,” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_routing_memory_turns_test.go#L139-L150>
11. “router_replay_run_display_test.go, lines 28–110, at e1e19724c,” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_run_display_test.go#L28-L110>
12. “[Bug] The Replay runs list (Sessions) takes 15–21 s on a large Replay: default to the last 24 h, scan in the background,” vllm-project/semantic-router, issue #8993. <https://github.com/vllm-project/semantic-router/issues/8993>
13. “router_replay_runs.go, lines 20–96, at e1e19724c,” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_runs.go#L20-L96>
14. “router_replay_api.go, lines 355–366, at e1e19724c,” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_api.go#L355-L366>
15. “router_routing_memory_api.go, lines 84–104, at e1e19724c,” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_routing_memory_api.go#L84-L104>
16. “router_replay_runs_test.go, lines 143–144, at e1e19724c,” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_runs_test.go#L143-L144>
17. “router.go, lines 128–134, at e1e19724c,” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router.go#L128-L134>
18. “router_replay_window_scans.go, lines 40–70, at e1e19724c,” vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/blob/e1e19724c35e854b1c4e2bc73d0f831c0f7d4857/src/semantic-router/pkg/extproc/router_replay_window_scans.go#L40-L70>
19. “Merge-queue run 49551219067 for pull request #8581, job 152569036895,” GitHub Actions, vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/actions/runs/49551219067/job/152569036895>
20. “[Test] Expand jailbreak classifier regression coverage across protocol codecs,” vllm-project/semantic-router, pull request #8581. <https://github.com/vllm-project/semantic-router/pull/8581>
21. “Merge-queue run 49559104937 for pull request #8581, job 152593950742,” GitHub Actions, vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/actions/runs/49559104937/job/152593950742>
22. “Run 49560943897 of pull request #9017, job 152600655370,” GitHub Actions, vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/actions/runs/49560943897/job/152600655370>
23. “[Bug] Encode a Chat reply in several text blocks as one content string,” vllm-project/semantic-router, pull request #9017. <https://github.com/vllm-project/semantic-router/pull/9017>
24. “Run 49560531499 of pull request #9014, job 152599177935,” GitHub Actions, vllm-project/semantic-router. <https://github.com/vllm-project/semantic-router/actions/runs/49560531499/job/152599177935>
25. “[Bug] Refuse a global.router.config_source other than file or kubernetes,” vllm-project/semantic-router, pull request #9014. <https://github.com/vllm-project/semantic-router/pull/9014>
26. “Latex Template for technical reports (template-technicalReport), commit 44052b8b261759cbc19d536acdb0114f7a4c0a34,” Northern Robotics Laboratory (NorLab), MIT License. <https://github.com/norlab-ulaval/template-technicalReport>
27. “latexGoodPractices, commit 181a47e2dc13813148453dd086fe345458ad3221,” Northern Robotics Laboratory (NorLab), MIT License. <https://github.com/norlab-ulaval/latexGoodPractices>
