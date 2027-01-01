# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.10.0] - 2027-01-01

### Added
- The built-in `no-trailing-period` rule reports a line of Markdown text that ends in a period. It skips ellipses, fenced and inline code, markup and a bare list marker (`1.`). The fix removes the period and is unsafe, so it needs `--unsafe-fixes`.

## [0.9.1] - 2026-09-28

### Fixed
- `no-forbidden-symbols` no longer reports characters that are markup syntax: HTML tags and their attributes (a semicolon in `style="…;"`), the bodies of `<style>` and `<script>` elements, and Hugo shortcode tags (`{{< … >}}`, `{{% … %}}`), including ones that span several lines. Text between tags is still checked.

## [0.9.0] - 2026-09-28

### Added
- `settings.no-forbidden-symbols.symbols` in `.doclint.yaml`: a list of single characters that replaces the rule's default list. An empty list flags nothing, an entry longer than one character is a config error, and `symbols` on a rule that has no symbol list is a config error. `doclint init` documents it in the starter config.

### Changed
- `no-forbidden-symbols` also reports semicolons (`;`) in Markdown text and frontmatter. The semicolon that closes an HTML character reference (`&nbsp;`, `&#8212;`, `&#x2014;`) is not reported, and fenced and inline code stay skipped.

## [0.8.0] - 2026-09-24

### Added
- The built-in `no-forbidden-symbols` rule reports em dashes and middle dots in Markdown text and frontmatter. It skips fenced and inline code, reports each occurrence at its character column, and leaves the wording to be fixed by hand.

## [0.7.6] - 2026-07-05

### Fixed
- `fmt` shortcode-indent pass no longer misreads a **complete shortcode tag with trailing content** as a multi-line opener. A line like `{{<figure … >}}</center>` ends in `</center>`, not `>}}`, so the previous suffix check (`!HasSuffix(">}}")`) classified it as an unterminated opener and swallowed the following line (e.g. `{{< /step >}}`) as a fake tag terminator. That left the internal depth counter off by one, so a later list-inline block never popped its stack and every subsequent standalone shortcode — such as `{{< steps >}}`/`{{< step >}}` blocks — was wrongly indented. Multi-line openers are now detected by the *absence of a tag terminator anywhere on the line* (`Contains`, not `HasSuffix`), so a complete tag followed by trailing markup is handled correctly.

## [0.7.5] - 2026-07-05

### Fixed
- `fmt` shortcode-indent pass now aligns list-item shortcode tags to the item's **actual continuation content** (the leading whitespace of its first direct prose line) instead of the theoretical marker-width column. Previously a block opened inline in a wide-marker list item — e.g. `10. {{< details … >}}` whose continuation prose sits at column 0 — had its inner tags and closer pushed to the marker column (4), one space past the sibling prose, adding unwanted indentation. Now they line up with the prose. When the item has no direct prose (a tag-only block such as a payment form), the pass still falls back to the marker-width column, preserving the previous behavior for those cases.

### Added
- `fmt` shortcode-indent is now configurable under a new `fmt.shortcode_indent` block in `.doclint.yaml`:
  - `enabled` (default `true`) — set `false` to leave all shortcode indentation exactly as authored.
  - `indent_width` (default `2`) — spaces added per nested-shortcode level.
  - `exclude` — a list of shortcode names whose entire subtree (opener through matching closer, single- or multi-line) is emitted verbatim, so shortcodes with carefully hand-aligned internals (e.g. `uplatnica` payment forms) are never re-indented.

  `doclint init` now documents these options in the starter config.

## [0.7.4] - 2026-07-05

### Fixed
- `fmt` shortcode-indent pass no longer cascades spurious indentation after a **single-line block shortcode** — one that opens and closes on the same line, e.g. `{{< alert >}}текст{{< /alert >}}`. Such a line was misread as a bare block opener because the pass only recognised *adjacent* compound tags (`}}{{`), not a compound line with text between the open and close. That incremented the internal depth counter with no matching closer, and because depth and the list-continuation stack are global for the whole document, the desync then made every following closer pop the wrong stack — leaving stale entries that wrongly indented every subsequent standalone shortcode (including single-tag shortcodes with no closer like `{{% tr-permanent-trivial-docs %}}` and unrelated top-level `{{< details >}}` blocks), with the indent growing at each nested level. Compound lines are now detected name-aware (a closer for the *same* shortcode name later on the line) and treated as net-zero, so they no longer corrupt depth tracking.

## [0.7.3] - 2026-07-04

### Changed
- `fmt` shortcode-indent pass no longer applies **tree-based re-indentation** to standalone shortcodes. Previously, nested shortcodes like `{{< step >}}` inside `{{< steps >}}` were pushed to 2/4/6-space indent based on nesting depth — this caused visual mismatch with content between tags (which stays at column 0) and risked 4+-space lines being misinterpreted as code blocks. Now standalone shortcodes pass through verbatim with whatever indentation the author wrote. The **list-continuation indent** feature (v0.7.1/v0.7.2) is preserved: shortcodes opened inline in a list item (`1. {{< details >}}`) still get their closers and inner pure-tag lines fixed to the marker's content column.

## [0.7.2] - 2026-07-04

### Fixed
- `fmt` shortcode-indent pass now re-indents **all** pure-tag shortcode lines inside a list-inline block to the list-continuation column, not just the closer. Previously a single-tag shortcode like `{{< euprava-payment >}}` between the list-inline opener (`7. {{< details >}}`) and its closer had its leading whitespace stripped to column 0. Now the list-continuation column (e.g. 3 for `7. `) is used as a base indent for every pure-tag line while the list-inline block is active; nested block shortcodes inside it add the normal depth-based indent on top of the base.

## [0.7.1] - 2026-07-04

### Changed
- `fmt` shortcode-indent pass now **re-indents closing shortcode tags** inside list items to the list-continuation column. When a shortcode opens inline in a list item (e.g. `1. {{< details "X" >}}`), the closing `{{< /details >}}` is indented to the marker's content column (3 spaces for `1. `, 2 for `- `) instead of being left at column 0 or whatever stray indent the author wrote. The pass tracks inline block-openers on a stack so multiple sequential list items each get their closer fixed independently. Already-correct indentation is unchanged (idempotent).

## [0.7.0] - 2026-07-03

### Added
- New built-in `blanks-around-center` rule: flags a `<center>…</center>` block that is not surrounded by blank lines. Goldmark (the parser Hugo uses) treats `<center>` as an HTML block whose scope runs until the next blank line; when markdown content (such as a list item `- text`) is placed directly after `</center>` without a separating blank, it is absorbed into the HTML block and never renders as markdown. Both sides are checked — missing blank before `<center>` and after `</center>`. Tags are matched case-insensitively and may be indented. Fenced code is skipped. Warning severity; safe autofix inserts a blank line on the offending side. The document's first and last lines are exempt.
- New built-in `blanks-around-thematic-break` rule: flags a thematic break (`---`, `***`, `___`, or spaced variants such as `- - -`) that is not surrounded by blank lines. Without the surrounding blank, `---` can be re-parsed as a setext heading underline instead of a horizontal rule, causing the intended separator to disappear. Hugo shortcode lines (`{{< … >}}`) immediately before `---` are recognised as block-level constructs (not paragraph text), so the `---` is still correctly flagged even though `isSetextText` would otherwise accept the shortcode line as heading text. Warning severity; safe autofix inserts a blank line on the offending side. Setext heading underlines — a `---` directly following plain paragraph text — are excluded (handled by `blanks-around-headings`). Fenced code and frontmatter `---` delimiters are never touched.
- `fmt` now re-indents Hugo shortcode tag lines by nesting depth (`shortcode-indent` pass). A line qualifies when its trimmed form starts with `{{<` or `{{%` — so shortcodes inline in a list item (`- {{< video >}}`) or used as a link target are left untouched. Depth tracking uses a two-pass approach: the first pass collects every shortcode name that has an explicit closing tag anywhere in the document; only those names are treated as block openers that increase depth. Single-tag shortcodes (`figure`, `video`, `link-card`) have no closer and are re-indented at the current depth without pushing children deeper. Multi-line parameter blocks (`{{< uplatnica\nkey="v"\n>}}`) are emitted as-is — re-indenting the opener would misalign its continuation lines — but the depth counter is updated when the closing `>}}` is reached. Content lines between shortcode tags are **never modified**: markdown is indentation-sensitive (4+ spaces = code block), and content inside shortcodes often carries continuation indent from a surrounding list. The pass is idempotent.
- `fmt` extension point: formatting passes are now registered into a `FormatRegistry` instead of being hardcoded in `Format`. `FormatWith(doc, reg)` accepts a custom registry; `Format(doc)` (unchanged signature) delegates to `FormatWith(doc, DefaultFormatRegistry())`. `TableAlignPass` and `ShortcodeIndentPass` implement the `FormatPass` interface (`Name() string`, `Apply([]byte) []byte`) in their own files. Adding a new pass requires one new file plus one `reg.Register(…)` call in `DefaultFormatRegistry()` — `format.go` is not touched.

## [0.6.0] - 2026-06-29

### Changed
- `no-broken-anchor` now validates **cross-page** anchors, not just in-page ones. A link whose fragment targets another page — a raw `[t](/section/page/#frag)`, or a Hugo `{{< relref "/section/page" >}}#frag` / `{{< relref "/section/page#frag" >}}` (anchor appended after the close, or inside the argument) — is resolved to the target markdown file under the nearest `content/` (or `content/<lang>`) directory and its fragment checked against that page's headings. This catches a silent-failure class Hugo itself misses: a `relref` build-fails on a bad page **path** but not on a bad **fragment**, so a wrong anchor renders fine and the jump does nothing. relref references are matched context-free, so they are found inside a markdown link, an HTML `href="…"` attribute, or bare text alike. Multilingual `content/<lang>` layouts and leaf/branch bundles (`index.md`/`_index.md`) are handled. Anything that cannot be resolved to a local file — a missing page, an external URL, a relative or named-parameter relref, or a page whose URL is remapped via `slug`/`url` front matter — is left unchecked, so the rule never guesses. Still no autofix (the intended target cannot be inferred).

## [0.5.3] - 2026-06-26

### Changed
- `list-marker-indent` now also re-indents a **margin closing shortcode** — a `{{< /details >}}` sitting at column 0 after an item whose bullets are already correct (the closer de-indented out to the left margin). The v0.5.2 body scan stops at any line back at the marker's indent, so such a closer was excluded and left at 0; it is now detected and lifted to the content column. A shortcode-name match guards a shortcode that wraps the whole list (its closer legitimately at the margin) so it is never touched. Tested for both the fix and the wrapping-shortcode non-case.

## [0.5.2] - 2026-06-26

### Changed
- `list-marker-indent` gets its autofix back, rebuilt correctly (v0.5.1 had removed it for mangling). The Unsafe fix (`--fix --unsafe-fixes`) now re-indents by **structure** rather than a single uniform shift: content outside the nested list — a leading paragraph, or a trailing closing shortcode that de-indented out of it — is set to the content column, and the list block is shifted as a whole so nested levels keep their relative depth. On the test corpus this fixes all 61 occurrences idempotently with no new errors, where the old shift over-indented already-correct lines (e.g. a leading paragraph at 3 pushed to 4). Covered by tests for the leading-paragraph, nesting, and trailing-closer cases.

## [0.5.1] - 2026-06-26

### Changed
- `list-marker-indent` is now **flag-only** (no autofix). The v0.5.0 unsafe fix did a uniform shift computed from the body's minimum indent, which over-indented an already-correct line when the body was itself inconsistently indented (e.g. a leading paragraph at a different column than its bullets — it pushed the paragraph to 4 while the bullets went to 3). Detection is unchanged; re-indent with your editor's reindent or by hand to the marker's content column.

## [0.5.0] - 2026-06-26

### Added
- New built-in `list-marker-indent` rule: flags a list item whose body is indented to fewer columns than the marker's content column (e.g. a 2-space body under a `1. ` item, which needs 3) — the foot-gun that makes an ordered list's numbering restart (`1. 1. 1.`). Warning severity; an **unsafe** autofix (`lint --fix --unsafe-fixes`) re-indents the body to the content column, preserving nested levels.
- Each rule now carries a human-readable `Title` and a before/after `Example`, rendered into its `docs/rules/<rule>.md` page (title heading, machine name, and "Flagged"/"Fixed" snippets). `doclint docs` also (re)generates a rule reference table into `README.md` between `<!-- rules:start -->` / `<!-- rules:end -->` markers, so the README can no longer drift from the rules.
- `lint --rule <name>` (repeatable) restricts the run to specific rule(s) — report or `--fix` just that rule, in a single file or across a tree (e.g. `doclint lint --fix --rule no-trailing-spaces content/page.md`). It tab-completes rule names and errors on an unknown or inactive rule.

### Changed
- Unified human-readable output across every command to one style: a status headline is ` <glyph> <message>` (`✓` ok / `⚠` warning / `ℹ` info, colored, the same glyphs the lint reporter uses), detail lines (changed files, paths) are indented beneath it, and counts pluralize properly. `lint --fix`/`--diff`, `fmt`, `init`, `cache`, `docs`, and `completion` now all follow it (previously each printed ad-hoc text such as `2 file(s) fixed` or `would reformat <path>`).

## [0.4.0] - 2026-06-26

### Added
- Lint result caching: `doclint lint` memoizes per-file findings under `os.UserCacheDir()/doclint`, keyed by a schema + doclint-version + config-hash + path + file-content hash, so re-linting unchanged files is near-instant. `--no-cache` disables it, `--cache-dir` overrides the location, and `doclint cache status` / `doclint cache clean` inspect or clear it. Only plain `lint` caches — `--fix`, `--diff`, and `fmt` always run fresh.
- `paths:` config field — default lint/fmt targets (each relative to the config file) used when `doclint lint`/`fmt` is run with no path arguments; explicit CLI paths still override. (The existing `ignore:` field already takes doublestar globs.)

## [0.3.0] - 2026-06-26

### Added
- `doclint completion <shell>` run in a terminal now offers to install the completion script to the conventional location for your shell, or prints clear manual steps if you decline — instead of only dumping the raw script. Piped or redirected (`source <(doclint completion zsh)`, `> file`) it still prints the raw script unchanged. `--print` forces the script; `--yes` installs without prompting.
- Findings now show whether they're auto-fixable: the human format marks each fixable row (`*` safe, `~` unsafe-only) and the footer summarizes `N fixable with --fix`; the compact format prints the same count; JSON gains `fixable` (bool) and `fix` (`safe`|`unsafe`|`none`) fields.
- New built-in `no-broken-anchor` rule: flags an in-page `[text](#fragment)` link whose fragment matches no heading in the same document. Heading ids are computed the way Hugo's default GitHub-style anchorize does (Unicode-aware, so Cyrillic headings resolve), honoring an explicit `## Heading {#id}`, the `-N` suffixes Hugo adds to duplicate headings, and anchors generated by shortcodes (`anchor="…"` parameters and the `{{< step >}}` → `#step-N` ordinals). Cross-page `page#frag` links (Hugo already build-fails those) and links inside fenced code are skipped. Warning severity, no autofix.
- Per-rule documentation links: every built-in finding carries the URL of its reference page. The human output ends with a `learn how to fix:` list mapping each rule that fired to its doc URL; `explain <rule>` prints the URL; JSON gains a `doc_url` field. Pages live in `docs/rules/<rule>.md`, generated from rule metadata by the new (hidden) `doclint docs` command — the rule's own description and detail are the single source of truth.

### Changed
- `no-trailing-spaces` now auto-fixes the unambiguous cases: a single stray trailing space and a whitespace-only line are stripped by `--fix` and `fmt` (Safe). A deliberate two-space hard line break is still never touched, and a run of three or more stays flag-only (the renderer turns it into a break, so the intent is ambiguous).

## [0.2.3] - 2026-06-26

### Fixed
- `lint --fix` no longer stacks two blank lines where a heading is butted directly against a list. `blanks-around-headings` (a blank after the heading) and `blanks-around-lists` (a blank before the list) both target the single newline between them; their insertions are now coalesced so exactly one blank line is added. `fmt` already collapsed the duplicate via its blank-run pass — this makes `lint --fix` (and `bun run lint:content-fix`) match.

## [0.2.2] - 2026-06-26

### Added
- Grouped, lipgloss-styled `human` output: findings are grouped under a per-file header in an eslint-"stylish" layout (severity glyph, aligned `line:col`, message, rule) with a one-line summary footer. The leading `line:col` token is kept literal so editors (GoLand/IDEA) linkify each row for click-to-jump. Degrades to plain text under `--no-color`/`NO_COLOR` and when stdout is not a terminal.
- `--format compact`: the previous flat `path:line:col [rule] severity message` output, ideal for CI and grep. The default `human` format auto-falls back to `compact` when stdout is not a terminal (pipes, CI, log capture), so machine consumers stay parseable; an explicit `--format human` is always honored.
- `doclint init`: writes a commented starter `.doclint.yaml` to the current directory (`--force` overwrites an existing one).
- Preflight config validation: a malformed `.doclint.yaml` now fails fast with a clear, file-prefixed message instead of being silently ignored — an unknown `default` preset; `enable`/`disable`/`settings` referencing an unknown rule (with a "did you mean …?" suggestion); or a custom rule with an unknown type, a missing required field, a bad regex, a duplicate/empty id, or an invalid severity.
- Shell completion for rule names (`doclint explain <TAB>`) and the `--format` values, alongside Cobra's generated `doclint completion <shell>`.

### Fixed
- `blanks-around-lists` no longer reports a missing blank line when the line directly above or below the list is a Hugo shortcode (`{{< … >}}` / `{{% … %}}`) or a CommonMark attribute block (`{.class}`). Those are Goldmark block constructs — a shortcode container edge or an attribute applied to the list — not prose that swallows or is absorbed by the list. markdownlint, parsing plain CommonMark, over-reports these boundaries; doclint now correctly ignores them (e.g. on a Hugo content corpus this cut the rule's findings by ~65%).

## [0.2.0] - 2026-06-25

### Added
- Built-in `table-column-count` rule: flags GFM table rows whose cell count differs from the header.
- Built-in `no-missing-space-atx` rule (markdownlint MD018): flags a glued `#Heading` (no space after the hashes) that CommonMark/Goldmark renders as literal text, with a safe one-space autofix; `fmt` applies it too.
- Built-in `heading-start-left` rule (markdownlint MD023): flags an ATX heading indented from the left margin (1-3 spaces cosmetic, 4+ demotes it to an indented code block and loses the heading), with a safe dedent autofix that `fmt` applies too; the fix is withheld when the heading is nested in a list item (dedenting would de-nest it).
- Built-in `blanks-around-fences` rule (markdownlint MD031): flags a fenced code block whose opening delimiter is butted against the preceding line or whose closing delimiter is butted against the following line (a fence glued to prose can fail to be parsed as a code block), with a safe blank-line autofix that `fmt` applies too; the document's first and last lines are exempt.
- Built-in `blanks-around-lists` rule (markdownlint MD032): flags a list block not surrounded by blank lines — a list line butted under a paragraph is swallowed as a lazy continuation (no list renders) and a paragraph butted under the last item is absorbed into it — with a safe blank-line autofix that `fmt` applies too; fenced code and frontmatter are skipped, and a Warning severity keeps a boundary mis-detection from hard-blocking deploys.
- Built-in `blanks-around-headings` rule (markdownlint MD022): flags an ATX or setext heading not surrounded by blank lines, with a safe blank-line autofix that `fmt` applies too; fenced code and frontmatter are skipped (a YAML `---` is never read as a setext underline), the document's first/last lines are exempt, a list-nested heading is left alone (de-nesting risk), and the setext above-blank is only added at a structural boundary so a multi-line setext heading is never split.
- Built-in `fenced-code-language` rule (markdownlint MD040): flags an opening code fence with an empty info string (no language identifier), which disables Hugo's Chroma syntax highlighting so the block renders as an unstyled plain code box (a quality/hygiene issue, not lost content); reported as a warning with no autofix because the correct language cannot be inferred. Closing delimiters carry no info string and are ignored.
- Built-in `no-alt-text` rule (markdownlint MD045): flags an inline image with empty or whitespace-only alt text (`![](url)` or `![ ](url)`) — the image renders but a screen reader announces nothing and search engines lose the image's textual signal, a real accessibility and SEO defect on a public multilingual site; reported as a warning with no autofix because meaningful alt text must be authored by a human. Image syntax inside an inline code span (`` `![](url)` ``) or a fenced code block is illustrative and ignored.
- Built-in `no-trailing-spaces` rule (markdownlint MD009): flags a line ending in a single stray trailing space or in three or more (which the renderer collapses back to a two-space break), and any whitespace-only line with trailing spaces; reported as a warning with **no autofix** by design — exactly two trailing spaces are a deliberate markdown hard line break, so the `fmt` pass never strips trailing whitespace and the line is surfaced for a human instead. Lines inside a fenced code block are significant content and are ignored.
- `fmt` aligns well-formed GFM table columns (shared per-column widths, preserved alignment colons); malformed tables are left untouched.

### Fixed
- `blanks-around-lists`: nested sublists and indented Hugo shortcodes (`{{< … >}}` / `{{% … %}}`) and attribute blocks (`{.class}`) are now treated as one list region, eliminating false-positive boundary findings inside list items.

## [0.1.2] - 2026-06-25

### Changed
- Release changelog renders linked short commit SHAs (`[sha](commit-url)`) and `@author`.

## [0.1.1] - 2026-06-25

### Fixed
- JSON output emits literal `<`/`>` instead of `<`/`>` (no HTML escaping).

### Added
- README documents the `enable`/`disable` configuration fields.

## [0.1.0] - 2026-06-25

### Added
- `lint` command: report findings with `--format human|json`, exit non-zero on errors.
- `lint --fix` with safe/unsafe fix tiers (`--unsafe-fixes`) and `--diff` preview.
- `fmt` command: idempotent, fence-aware markdown spacing normalizer (`--check`/`--diff`).
- Built-in `details-blank-line` rule with a safe autofix.
- Declarative custom rules in `.doclint.yaml`: `required`, `length`, `not_equal`, `match`, `deny`.
- Markdown (frontmatter) and data-file (YAML/TOML/JSON) linting.
- Inline suppression (`<!-- doclint-disable-next-line <rule> -->`) with unused-directive warnings.
- `list` and `explain` commands; discoverable `.doclint.yaml` configuration.
- Cross-platform release binaries via GoReleaser.
