package builtin

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/openserbia/doclint/pkg/document"
	"github.com/openserbia/doclint/pkg/rule"
)

// listMarkerOnly matches a line that holds nothing but an ordered-list marker
// ("1."), whose dot is syntax.
var listMarkerOnly = regexp.MustCompile(`^\s*\d+\.$`)

// NoTrailingPeriod flags a line of Markdown text that ends in a period.
type NoTrailingPeriod struct{}

func (NoTrailingPeriod) Meta() rule.Meta {
	return rule.Meta{
		Name:        "no-trailing-period",
		Title:       "Trailing period",
		Description: "do not end a line of text with a period",
		Detail: "A line of Markdown text, including frontmatter, must not end in a " +
			"period. That covers the last sentence of a paragraph, a list item, a " +
			"heading and a blockquote, and the end of a wrapped line. A sentence " +
			"that ends in the middle of a line is not reported. An ellipsis (...) " +
			"is not a period and is left alone, and so are fenced and inline " +
			"code, markup (HTML tags and Hugo shortcode tags) and a bare " +
			"ordered-list marker such as `1.`. The fix removes the period. It is " +
			"unsafe because the period may belong to an abbreviation such as " +
			"`etc.`, so it is applied only with --unsafe-fixes.",
		Severity: rule.Warning,
		Formats:  []document.Format{document.Markdown},
		Safety:   rule.Unsafe,
		Example: rule.Example{
			Bad:  "Run the linter before every commit.",
			Good: "Run the linter before every commit",
		},
	}
}

func (r NoTrailingPeriod) Check(doc *document.Document, report func(rule.Finding)) {
	var markup markupState
	for _, ln := range doc.Lines {
		inMarkup := markup.mask(ln.Text)
		if ln.InFence {
			continue
		}
		text := strings.TrimRight(ln.Text, " \t\r")
		last := len(text) - 1
		if last < 0 || text[last] != '.' || inMarkup[last] {
			continue
		}
		if strings.HasSuffix(text, "..") || listMarkerOnly.MatchString(text) || insideCodeSpan(last, codeSpanRanges(text)) {
			continue
		}
		report(rule.Finding{
			Rule:     r.Meta().Name,
			Path:     doc.Path,
			Line:     ln.Num,
			Col:      utf8.RuneCountInString(text[:last]) + 1,
			Message:  "line ends with a period",
			Severity: rule.Warning,
			Safety:   rule.Unsafe,
			Fixes:    []rule.TextEdit{{Start: ln.Start + last, End: ln.Start + last + 1, NewText: ""}},
		})
	}
}
