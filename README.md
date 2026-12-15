# vLLM Semantic Router — CI Regression Investigation

**Independent open-source engineering case study** · Samson Liu ([@samsonliu11](https://github.com/samsonliu11)) · December 15, 2026

[Read the technical report (PDF)](report/CI-Investigation-Report-9011.pdf) · [Markdown edition](report/CI-Investigation-Report-9011.md) · [Proposed patch](report/Proposed-Upstream-Fix.patch) · [Reproduction and build guide](report/BUILD.md)

## Problem

The Router Contracts CI job for [PR #9011](https://github.com/vllm-project/semantic-router/pull/9011) failed in `TestAReplayRunLinksItsRoutingMemory`. The investigation sought to determine whether the failure was introduced by the DSL patch or was already present upstream.

## Root cause

- [#8912](https://github.com/vllm-project/semantic-router/pull/8912) introduced a test with fixed historical fixture timestamps.
- [#8994](https://github.com/vllm-project/semantic-router/pull/8994) introduced a 24-hour default Replay runs query window.
- Their combination excluded those fixtures, leaving `runs.Data` empty. The same assertion failed on the unmodified CI base and the CI merge commit.

The proposed one-line test-only change uses the existing `replayRunsEver` endpoint (an explicit 3650-day window). It does not change production code. At investigation time this was a proposed fix; see Upstream Resolution below for the subsequent upstream change.

## Recorded results

| Revision / experiment | Targeted test passes |
| --- | ---: |
| Before #8994 (`1a8d73d94`) | 20/20 |
| Unmodified CI base (`e1e19724c`) | 0/30 |
| CI merge commit (`1fbd975a5`) | 0/30 |
| Investigation-time upstream main (`12de3aa74`) | 0/15 |
| CI base with proposed fix | 20/20 |
| Investigation-time main with proposed fix | 20/20 |

On each of the two patched revisions, all 33 related tests passed locally. The unmodified CI base and CI merge revision also exhibited the same failing test set under default and three shuffled whole-package runs. See the [original CI job](https://github.com/vllm-project/semantic-router/actions/runs/49555678529/job/152581869335) and [full evidence index](report/CI-Investigation-Report-9011.pdf).

## Upstream Resolution

The upstream regression was resolved on December 15, 2026, in [PR #9021](https://github.com/vllm-project/semantic-router/pull/9021), authored by Xunzhuo Liu, closing [issue #9020](https://github.com/vllm-project/semantic-router/issues/9020).

The merged [commit `313ca5ac6e`](https://github.com/vllm-project/semantic-router/commit/313ca5ac6e72bab54cd0459af4f23bcc13ff8c2f) identifies the same interaction between #8912 and #8994 and makes the same one-line, test-only change described in this investigation:

```diff
- require.Equal(t, 200, replayAPIJSON(t, router, "/api/v1/observability/replays/runs", &runs))
+ require.Equal(t, 200, replayAPIJSON(t, router, replayRunsEver, &runs))
```

The commit is present in upstream `main` at the inspected revision [`e4f0c6516`](https://github.com/vllm-project/semantic-router/commit/e4f0c6516). This corroborates the recorded root cause and proposed fix. The upstream patch was authored separately; this case study does not claim authorship of #9021 or that the upstream change was based on this report.

A second CI attempt for #9011 also reported `TestAReplayRunLinksItsRoutingMemory` as a failure outside the shadow-selected packages ([run 49555678529, attempt 2](https://github.com/vllm-project/semantic-router/actions/runs/49555678529/attempts/2)). A fresh CI run on a revision containing the upstream fix has not been verified as part of this update.

The original report, evidence, and checksum manifest remain unchanged as a historical snapshot. This section records the subsequent upstream resolution.

## Engineering approach

- Controlled comparison across pinned Git revisions and repeated targeted tests.
- Dependency analysis, test-order experiments, and comparison with other affected CI jobs.
- Minimal, test-only patch with recorded regression verification.
- A 25-page technical report with LaTeX sources and a checksum-verified evidence bundle.

## Repository contents

| Path | Purpose |
| --- | --- |
| [`report/`](report/) | Original investigation bundle, preserved as a historical snapshot |
| [`report/evidence/`](report/evidence/) | 40 evidence files: original downloads, redacted copies and derived summaries |
| [`report/latex/`](report/latex/) | LaTeX source, bibliography, figures, code excerpts and template licenses |
| [`report/SHA256SUMS.txt`](report/SHA256SUMS.txt) | SHA-256 manifest for the original bundle |
| [`LICENSES.md`](LICENSES.md) | Third-party attribution and licensing scope |

## Verify or rebuild

```sh
cd report
shasum -a 256 -c SHA256SUMS.txt
```

With the documented TeX Live 2026 toolchain:

```sh
cd latex
latexmk
```

The build output is `report/latex/build/technicalReport-9011.pdf` (from the repository root). The original author-side build record documents a byte-identical rebuild from an independently extracted archive. Rebuilding the PDF does not rerun the Go experiments. See [BUILD.md](report/BUILD.md) and Appendix A for reproduction details. The original snapshot records the installation-time PATH configuration; the current local shell may already have TeX Live on PATH.

## Limitations and provenance

The proposed fix was tested locally on Intel macOS, not Linux CI. The full extproc package with the fix, full project checks with the fix, and inferred time-window boundary cases were not executed. Some repeated-run evidence is provided as counted summaries rather than full logs. Local paths were redacted as described in the report. Experimental conclusions are scoped to the tested revisions and CI records examined as of December 15, 2026. The Upstream Resolution section records a later source-code verification, not a new test run.

AI-assisted tools were used during the investigation, implementation of the proposed fix, and report preparation. The evidence and recorded verification results are provided for independent scrutiny.

This is a personal, independent case study, not an official vLLM, NorLab or Université Laval publication or endorsement. Third-party code and template materials retain their respective licenses. See [LICENSES.md](LICENSES.md).
