# CI Failure Investigation — PR #9011 (report SR-CI-9011)

Root cause analysis of the failed Router Contracts job of pull request
[vllm-project/semantic-router#9011](https://github.com/vllm-project/semantic-router/pull/9011).
Author: Samson Liu ([@samsonliu11](https://github.com/samsonliu11)), independent
open source contributor. Investigation date: December 15, 2026.

**Finding.** `TestAReplayRunLinksItsRoutingMemory` fails because upstream #8912
(the test, with a fixture dated 2026-11-16) and upstream #8994 (a 24-hour default
window for the Replay runs list) were first combined on `main` in `e1e19724c`.
Under the tested conditions the failure is deterministic. No changes to #9011
are indicated to resolve this specific CI failure. A one-line, test-only
upstream fix is proposed; it was validated locally on macOS, not in Linux CI.

This is an independent report. It is not an official publication of, and is not
endorsed by, the vLLM project, the Northern Robotics Laboratory (NorLab) or
Université Laval. Only the MIT-licensed NorLab report template is reused, for its
layout and typography.

## Contents

| Path | Description |
|---|---|
| `CI-Investigation-Report-9011.pdf` | The report (25 pages), typeset with pdfLaTeX from `latex/` |
| `CI-Investigation-Report-9011.md` | The same report as Markdown text |
| `Maintainer-Comment.txt` | Proposed comment for #9011 (Markdown); **not posted** |
| `Proposed-Upstream-Fix.patch` | One-line test change against upstream `main` `12de3aa74` (`git diff --full-index`) |
| `README.md` | This file |
| `BUILD.md` | Toolchain, build command and build verification |
| `SHA256SUMS.txt` | SHA-256 of every other file in the bundle |
| `latex/` | LaTeX sources: main file, adapted template style, sections, figure, bibliography, code excerpts, template licenses |
| `evidence/` | The 40 evidence files the report is based on |

## Evidence

`evidence/` holds 40 files, identical to `evidence/` of the original
investigation directory. Appendix B of the report lists every file with its
provenance class:

| Class | Files | Meaning |
|---|---|---|
| Unmodified | 10 | As downloaded or written: the three full CI job logs (`gh run view --log` format), GitHub API JSON metadata, the merge-order analysis and the validated patch |
| Redacted copy | 15 | Local test outputs in which absolute temporary paths are replaced by `<worktree:NAME>`, `<tmp>`, `<gobuild>` or `~`; no result, test name, timing or exit status was changed |
| Derived | 15 | Excerpts and counted summaries, source excerpts, the #8994 diff and analysis notes, written without local paths |

An earlier summary gave 44 files for `evidence/`. 44 is the total of the
original investigation directory: the 40 evidence files plus the four
top-level deliverables of the first edition (Markdown report, PDF, maintainer
comment, patch). No evidence file was added or removed. See Section 10.4 of
the report.

Original project identifiers are kept unchanged, including test names, source
code identifiers and CI job names. Some of them refer to AI-related products,
for example subtest names in the package logs and `store.HarnessClaudeCode` in a
source excerpt.

## Licenses

- **Report template.** `latex/technicalReportStyle.tex` and
  `latex/technicalReport-9011.tex` are derived from the NorLab technical report
  template ([norlab-ulaval/template-technicalReport](https://github.com/norlab-ulaval/template-technicalReport),
  commit `44052b8b261759cbc19d536acdb0114f7a4c0a34`),
  MIT License, Copyright (c) 2018 Northern Robotics Laboratory: see `latex/LICENSE`.
  `latex/latexGoodPractices/preamble.tex` is unmodified from the template's
  submodule ([norlab-ulaval/latexGoodPractices](https://github.com/norlab-ulaval/latexGoodPractices),
  commit `181a47e2dc13813148453dd086fe345458ad3221`), MIT License:
  see `latex/latexGoodPractices/LICENSE`. The changes made to the template are
  listed at the top of `latex/technicalReportStyle.tex` and in `BUILD.md`.
- **Upstream code excerpts.** The `.go` files in `latex/code/` are verbatim
  excerpts of vllm-project/semantic-router at `e1e19724c`, which is licensed
  under the Apache License, Version 2.0: see `latex/code/NOTICE.md` and
  `latex/code/LICENSE-Apache-2.0.txt`.

## Rebuilding and checking

To check the files: `shasum -a 256 -c SHA256SUMS.txt` (run from this directory).

To rebuild the PDF, see `BUILD.md`. In short, with TeX Live 2026:

```bash
cd latex && latexmk && cp build/technicalReport-9011.pdf ../CI-Investigation-Report-9011.pdf
```

Rebuilding the report does not run any test; every result comes from `evidence/`.
