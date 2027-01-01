package builtin_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/openserbia/doclint/pkg/document"
	"github.com/openserbia/doclint/pkg/rule"
	"github.com/openserbia/doclint/pkg/rule/builtin"
)

func TestNoTrailingPeriod(t *testing.T) {
	raw := []byte(strings.Join([]string{
		"---",
		"title: A sentence.",
		"---",
		"# Heading.",
		"Привет. Мир.",
		"One. Two",
		"Wait...",
		"Trailing space. ",
		"- item.",
		"1.",
		"2. item.",
		"`code.`",
		"```text",
		"fenced.",
		"```",
		"<br/>",
		`<div title="x.`,
		`  y.">ok</div>`,
		"Windows ending.\r",
	}, "\n") + "\n")
	doc, err := document.ParseMarkdown("test.md", raw)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	var fixed []string
	(builtin.NoTrailingPeriod{}).Check(doc, func(f rule.Finding) {
		got = append(got, fmt.Sprintf("%d:%d", f.Line, f.Col))
		if f.Rule != "no-trailing-period" || f.Severity != rule.Warning || f.Safety != rule.Unsafe || len(f.Fixes) != 1 {
			t.Errorf("finding %+v, want warning with one unsafe fix", f)
		}
		e := f.Fixes[0]
		fixed = append(fixed, string(raw[e.Start:e.End]))
	})
	want := []string{"2:18", "4:10", "5:12", "8:15", "9:7", "11:8", "19:15"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("got %v, want %v", got, want)
	}
	for _, s := range fixed {
		if s != "." {
			t.Errorf("fix removes %q, want the period", s)
		}
	}
}
