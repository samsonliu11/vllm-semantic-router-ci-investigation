# Building report SR-CI-9011

The PDF is compiled from the LaTeX sources in `latex/` with pdfLaTeX, latexmk
and bibtex8 (biblatex with the `bibtex8` backend, as configured by the
template's preamble). No other engine or bibliography backend is used.

## Toolchain

TeX Live 2026, installed for the current user only, in `~/texlive-user/2026`
(207 MB). Nothing outside that directory was changed, and the shell `PATH` was
not modified permanently; the build prepends the TeX Live binary directory for
each command.

- Installer: `install-tl-unx.tar.gz` from `mirror.ctan.org` (TeX Live
  revision 80605); its SHA-512 checksum was verified before use.
- Installation profile: `scheme-basic`, `TEXDIR ~/texlive-user/2026`, no
  documentation or source files, no system `PATH` changes (`instopt_adjustpath 0`),
  letter paper as the default (`instopt_letter 1`).
- Packages added with `tlmgr install` (tlmgr revision 80687):
  acronym, biblatex, biblatex-ieee, bibtex8, bigfoot, booktabs, caption,
  csquotes, enumitem, everysel, fp, import, inconsolata, lastpage, latexmk,
  lipsum, listings, logreq, microtype, nag, nowidow, pgf, ragged2e, sectsty,
  siunitx, tabu, translations, upquote, varwidth, xcolor, xkeyval, xstring,
  xurl, yafoot, zref. (`fnpos.sty`, used by the template style, is part of
  yafoot.)

Versions used for the PDF in this bundle:

| Component | Version |
|---|---|
| pdfTeX | 3.141592653-2.6-1.40.29 (TeX Live 2026) |
| LaTeX2e | 2026-11-01; L3 programming layer 2026-12-02 |
| latexmk | 4.90 (25 November 2026) |
| bibtex8 | 0.99d-x4.03 (8-bit Big BibTeX) |
| biblatex | 3.23 (2026/11/29), style `ieee` (biblatex-ieee) |

## Template

- [norlab-ulaval/template-technicalReport](https://github.com/norlab-ulaval/template-technicalReport),
  commit `44052b8b261759cbc19d536acdb0114f7a4c0a34` (2020-04-28), cloned
  recursively. MIT License, Copyright (c) 2018 Northern Robotics Laboratory.
- Submodule [norlab-ulaval/latexGoodPractices](https://github.com/norlab-ulaval/latexGoodPractices),
  commit `181a47e2dc13813148453dd086fe345458ad3221` (2017-12-18). MIT License.

Files used from the template:

| Bundle file | Origin |
|---|---|
| `latex/latexGoodPractices/preamble.tex` | Unmodified (byte-identical) |
| `latex/latexGoodPractices/LICENSE`, `latex/LICENSE` | Unmodified |
| `latex/technicalReportStyle.tex` | Adapted; the changes are listed in its header |
| `latex/technicalReport-9011.tex` | Derived from the template's main file: report metadata, document structure |

The template's logos, example bibliography and example content are not
included. Changes to the template's style:

- The institutional logos and postal address are removed, so that the report
  does not suggest an affiliation with the template's authors. A disclaimer on
  the title page states that the report is independent.
- The title block adds a subtitle, the author's GitHub handle and affiliation,
  a report information table and the disclaimer. The version table is kept.
- **tabu replaced by tabularx in the title block.** tabu v2.9, as shipped in
  TeX Live 2026, stops with `Undefined control sequence` (`\tabu@naturalX@save`
  in `\tabu@cleanup`). The unmodified template fails in the same way, so this is
  a tabu incompatibility, not a consequence of the adaptation. The preamble
  still loads tabu, unchanged; the report itself does not use it.
- Page geometry, section fonts, caption style, the `n/N` page footer and
  footnote placement are those of the template.

`latex/reportSetup.tex` holds the report's own additions: T1 fonts (Latin
Modern, Inconsolata for code), microtype, listings styles for Go, shell output,
unified diffs and Markdown, link macros for commits, pull requests, runs and
source lines, and the following build-related settings, each documented in the
file:

- Inline code (`\code`) keeps spaces. hyperref loads `url` without
  `obeyspaces`, which would print `go test` as `gotest`.
- `\needspace` (the measuring variant of needspace.sty's `\Needspace`; the
  package is not installed) keeps headings with the text that follows them.
- Short listings are kept on one page (`\keeplisting`).
- `\DeclareEncodingSubset{TS1}{zi4}{0}`: the LaTeX kernel files Inconsolata
  under TS1 subset 9, so the upright backtick of `upquote` would be taken from
  Computer Modern typewriter, which is only available as a bitmap font. The
  Inconsolata TS1 metric (`ts1-zi4r`) contains the glyph.
- biblatex's citation-order rerun check is disabled. With the template's
  `sorting=none` and the bibtex8 backend, biblatex 3.23 otherwise asks for a
  BibTeX rerun after every run. bibtex8 takes the citation order from the
  `.aux` file, which latexmk tracks, so the references stay in citation order.

## Build

From the bundle directory:

```bash
cd latex
PATH="$HOME/texlive-user/2026/bin/universal-darwin:$PATH" latexmk
cp build/technicalReport-9011.pdf ../CI-Investigation-Report-9011.pdf
```

`latex/latexmkrc` sets the build:

- `$pdf_mode = 1` (pdfLaTeX), with `-interaction=nonstopmode -halt-on-error -file-line-error`;
- `$bibtex = 'bibtex8 --wolfgang %O %B'`;
- output in `latex/build/`, with `BIBINPUTS` extended so that bibtex8 finds
  `references.bib` from there;
- `SOURCE_DATE_EPOCH=1797292800` and `FORCE_SOURCE_DATE=1`: the PDF creation
  and modification dates are fixed at 2026-12-15 00:00:00 UTC, the document
  ID is derived from them, and the build machine's time zone is not recorded.

From a clean `build/` directory latexmk runs pdflatex, bibtex8, pdflatex,
bibtex8 and pdflatex, then stops because nothing has changed. On another
platform, replace `universal-darwin` with the platform's TeX Live binary
directory.

## Verification of the PDF in this bundle

| Check | Result |
|---|---|
| latexmk exit status | 0 |
| Pages | 25 (footer `n/25` on every page) |
| Undefined references or citations, rerun requests | none |
| bibtex8 | 27 entries, no warnings, no errors |
| Overfull and underfull boxes | none |
| Fonts | 15 Type 1 fonts (Latin Modern, Inconsolata), all embedded as subsets; no Type 3 (bitmap) fonts; no LaTeX font warnings or missing characters |
| `nag` (l2tabu, orthodox) | "No complaints by nag" |
| PDF metadata | Title "CI Failure Investigation — PR #9011", author "Samson Liu", subject "Root Cause Analysis of an Upstream Replay Runs Test Regression", keywords set; dates 2026-12-15T00:00:00Z |
| Links | 49 external links, all to `https://github.com/`; 74 internal links; 18 bookmarks |
| Text | No local file paths and no e-mail addresses |
| Visual inspection | Every page rendered and checked: headings, tables, listings (line numbers, wrapped lines, diff colours), timeline figure, references |

Warnings that remain in `build/technicalReport-9011.log` and are expected:

- `Package biblatex Warning: Using fall-back bibtex backend`: the template
  selects `backend=bibtex8`, which biblatex supports with reduced features.
- `LaTeX Warning: Command \underbar has changed` and `... \underline has changed`:
  raised by sectsty 2.0.2 (2002), loaded by the template's style, whose
  `\CheckCommand` tests predate the current LaTeX kernel. Section headings are
  not affected.

## Not part of the bundle

`latex/build/` (auxiliary files and the compiled PDF), editor and system files
are not included. `SHA256SUMS.txt` lists every file that is.
