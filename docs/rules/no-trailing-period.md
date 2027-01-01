# Trailing period

`no-trailing-period`

> do not end a line of text with a period

- **Default severity:** warning
- **Fix:** unsafe autofix, applied only with `doclint lint --fix --unsafe-fixes`

## How to fix

A line of Markdown text, including frontmatter, must not end in a period. That covers the last sentence of a paragraph, a list item, a heading and a blockquote, and the end of a wrapped line. A sentence that ends in the middle of a line is not reported. An ellipsis (...) is not a period and is left alone, and so are fenced and inline code, markup (HTML tags and Hugo shortcode tags) and a bare ordered-list marker such as `1.`. The fix removes the period. It is unsafe because the period may belong to an abbreviation such as `etc.`, so it is applied only with --unsafe-fixes.

## Example

Flagged:

```markdown
Run the linter before every commit.
```

Fixed:

```markdown
Run the linter before every commit
```

---

_Generated from `doclint` rule metadata — run `doclint docs` to refresh; do not edit by hand._
