package main

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/yuin/goldmark/text"
)

func rule(from, to string) []Rule {
	return []Rule{{Name: "test", From: regexp.MustCompile(from), To: to}}
}

// lines joins the given strings with "\n" and appends a trailing newline,
// so each argument reads as one line of the multi-line input.
func lines(ls ...string) string {
	return strings.Join(ls, "\n") + "\n"
}

func TestApply(t *testing.T) {
	tests := []struct {
		name     string
		rules    []Rule
		source   string
		expected string
	}{
		{
			name:     "basic_replacement",
			rules:    rule(`\b(XYZ-\d+)\b`, "[$1](https://example.com/$1)"),
			source:   "The issue is described in XYZ-1234.\n",
			expected: "The issue is described in [XYZ-1234](https://example.com/XYZ-1234).\n",
		},
		{
			name:     "skips_code_block",
			rules:    rule(`\b(XYZ-\d+)\b`, "[$1](https://example.com/$1)"),
			source:   "See XYZ-1234.\n\n```\nXYZ-5678\n```\n",
			expected: "See [XYZ-1234](https://example.com/XYZ-1234).\n\n```\nXYZ-5678\n```\n",
		},
		{
			name:     "skips_inline_code",
			rules:    rule(`\b(XYZ-\d+)\b`, "[$1](https://example.com/$1)"),
			source:   "See `XYZ-1234` for details.\n",
			expected: "See `XYZ-1234` for details.\n",
		},
		{
			name:     "skips_link",
			rules:    rule(`\b(XYZ-\d+)\b`, "[$1](https://example.com/$1)"),
			source:   "See [XYZ-1234](https://example.com/XYZ-1234) for details.\n",
			expected: "See [XYZ-1234](https://example.com/XYZ-1234) for details.\n",
		},
		{
			name: "pipeline",
			rules: []Rule{
				{Name: "a", From: regexp.MustCompile(`foo`), To: "bar", Priority: 0},
				{Name: "b", From: regexp.MustCompile(`bar`), To: "baz", Priority: 1},
			},
			source:   "foo\n",
			expected: "baz\n",
		},
		{
			name:     "multiple_capture_groups",
			rules:    rule(`(\d{4})-(\d{2})-(\d{2})`, "$2/$3/$1"),
			source:   "2024-01-15\n",
			expected: "01/15/2024\n",
		},
		{
			name:     "no_match",
			rules:    rule(`\b(XYZ-\d+)\b`, "[$1](https://example.com/$1)"),
			source:   "Nothing to match here.\n",
			expected: "Nothing to match here.\n",
		},
		{
			name:     "mixed_content",
			rules:    rule(`\b(XYZ-\d+)\b`, "[$1](https://example.com/$1)"),
			source:   "Start XYZ-1234, then `XYZ-5678` and [XYZ-9999](https://x.com), end XYZ-0001.\n",
			expected: "Start [XYZ-1234](https://example.com/XYZ-1234), then `XYZ-5678` and [XYZ-9999](https://x.com), end [XYZ-0001](https://example.com/XYZ-0001).\n",
		},
		{
			name:     "empty_input",
			rules:    rule(`foo`, "bar"),
			source:   "",
			expected: "",
		},
		{
			name:     "url_only",
			rules:    rule(`\b(ABC-\d+)\b`, "[$1](https://example.com/$1)"),
			source:   "https://example.com/ABC-999\n",
			expected: "https://example.com/ABC-999\n",
		},
		{
			name:     "url_in_prose",
			rules:    rule(`\b(ABC-\d+)\b`, "[$1](https://example.com/$1)"),
			source:   "See https://example.com/ABC-999 and also ABC-111 for details.\n",
			expected: "See https://example.com/ABC-999 and also [ABC-111](https://example.com/ABC-111) for details.\n",
		},
		{
			name:     "heading",
			rules:    rule(`\b(XYZ-\d+)\b`, "[$1](https://example.com/$1)"),
			source:   "# See XYZ-1234\n\n## Also XYZ-5678 here\n",
			expected: "# See [XYZ-1234](https://example.com/XYZ-1234)\n\n## Also [XYZ-5678](https://example.com/XYZ-5678) here\n",
		},

		// Cookbook: practical rule recipes as executable examples.
		{
			// `#123` -> GitHub issue link. \B avoids matching inside words
			// (e.g. "abc#123") while still matching at line start.
			name: "github_issue_autolink",
			rules: []Rule{{
				Name: "gh_issue",
				From: regexp.MustCompile(`\B#(\d+)\b`),
				To:   "[#$1](https://github.com/owner/repo/issues/$1)",
			}},
			source:   "Fixes #123 and closes #456.\n",
			expected: "Fixes [#123](https://github.com/owner/repo/issues/123) and closes [#456](https://github.com/owner/repo/issues/456).\n",
		},
		{
			// `owner/repo#N` -> cross-repo issue link.
			name: "github_cross_repo_autolink",
			rules: []Rule{{
				Name: "gh_cross_repo",
				From: regexp.MustCompile(`\b([\w.-]+/[\w.-]+)#(\d+)\b`),
				To:   "[$1#$2](https://github.com/$1/issues/$2)",
			}},
			source:   "See anthropics/claude-code#100 for context.\n",
			expected: "See [anthropics/claude-code#100](https://github.com/anthropics/claude-code/issues/100) for context.\n",
		},
		{
			// Jira ticket -> browse URL.
			name: "jira_ticket_autolink",
			rules: []Rule{{
				Name: "jira",
				From: regexp.MustCompile(`\b([A-Z][A-Z0-9]+-\d+)\b`),
				To:   "[$1](https://company.atlassian.net/browse/$1)",
			}},
			source:   "Rolled back by PROJ-42 (depends on INFRA-7).\n",
			expected: "Rolled back by [PROJ-42](https://company.atlassian.net/browse/PROJ-42) (depends on [INFRA-7](https://company.atlassian.net/browse/INFRA-7)).\n",
		},
		{
			// `RFC N` -> IETF datatracker link.
			name: "rfc_autolink",
			rules: []Rule{{
				Name: "rfc",
				From: regexp.MustCompile(`\bRFC\s+(\d+)\b`),
				To:   "[RFC $1](https://datatracker.ietf.org/doc/html/rfc$1)",
			}},
			source:   "HTTP semantics are defined in RFC 9110 (obsoletes RFC 7231).\n",
			expected: "HTTP semantics are defined in [RFC 9110](https://datatracker.ietf.org/doc/html/rfc9110) (obsoletes [RFC 7231](https://datatracker.ietf.org/doc/html/rfc7231)).\n",
		},
		{
			// `CVE-YYYY-NNNN` -> NVD link.
			name: "cve_autolink",
			rules: []Rule{{
				Name: "cve",
				From: regexp.MustCompile(`\b(CVE-\d{4}-\d{4,})\b`),
				To:   "[$1](https://nvd.nist.gov/vuln/detail/$1)",
			}},
			source:   "Patched CVE-2021-44228 (aka Log4Shell).\n",
			expected: "Patched [CVE-2021-44228](https://nvd.nist.gov/vuln/detail/CVE-2021-44228) (aka Log4Shell).\n",
		},
		{
			// `@user` -> GitHub profile. Leading delimiter captured in $1 so
			// it's preserved and email addresses like `me@example.com` don't match.
			name: "user_mention_autolink",
			rules: []Rule{{
				Name: "mention",
				From: regexp.MustCompile(`(^|\s)@([a-zA-Z0-9][-a-zA-Z0-9]{0,38})\b`),
				To:   "${1}[@$2](https://github.com/$2)",
			}},
			source:   "Thanks @alice and @bob-the-builder for the review! Ignore me@example.com.\n",
			expected: "Thanks [@alice](https://github.com/alice) and [@bob-the-builder](https://github.com/bob-the-builder) for the review! Ignore me@example.com.\n",
		},
		{
			// `v1.2.3` -> GitHub release link.
			name: "semver_release_autolink",
			rules: []Rule{{
				Name: "release",
				From: regexp.MustCompile(`\b(v\d+\.\d+\.\d+)\b`),
				To:   "[$1](https://github.com/owner/repo/releases/tag/$1)",
			}},
			source:   "Upgrade path: v1.2.3 -> v1.3.0.\n",
			expected: "Upgrade path: [v1.2.3](https://github.com/owner/repo/releases/tag/v1.2.3) -> [v1.3.0](https://github.com/owner/repo/releases/tag/v1.3.0).\n",
		},
		{
			// Replacement still fires when wrapped in emphasis / strong.
			name: "replacement_inside_emphasis",
			rules: []Rule{{
				Name: "ticket",
				From: regexp.MustCompile(`\b(XYZ-\d+)\b`),
				To:   "[$1](https://example.com/$1)",
			}},
			source:   "Priority: **XYZ-1** and *XYZ-2*.\n",
			expected: "Priority: **[XYZ-1](https://example.com/XYZ-1)** and *[XYZ-2](https://example.com/XYZ-2)*.\n",
		},
		{
			// List items and blockquotes are plain text too.
			name: "replacement_inside_list_and_blockquote",
			rules: []Rule{{
				Name: "ticket",
				From: regexp.MustCompile(`\b(XYZ-\d+)\b`),
				To:   "[$1](https://example.com/$1)",
			}},
			source:   "- first: XYZ-1\n- second: XYZ-2\n\n> quoted XYZ-3\n",
			expected: "- first: [XYZ-1](https://example.com/XYZ-1)\n- second: [XYZ-2](https://example.com/XYZ-2)\n\n> quoted [XYZ-3](https://example.com/XYZ-3)\n",
		},
		{
			// Raw HTML blocks are preserved as-is; surrounding prose is still processed.
			name: "skips_html_block",
			rules: []Rule{{
				Name: "ticket",
				From: regexp.MustCompile(`\b(XYZ-\d+)\b`),
				To:   "[$1](https://example.com/$1)",
			}},
			source:   "<div class=\"note\">XYZ-1 kept raw</div>\n\nBut XYZ-2 gets linked.\n",
			expected: "<div class=\"note\">XYZ-1 kept raw</div>\n\nBut [XYZ-2](https://example.com/XYZ-2) gets linked.\n",
		},
		{
			// GFM strikethrough: rule still fires on text wrapped in ~~ ~~.
			name: "replacement_inside_strikethrough",
			rules: []Rule{{
				Name: "ticket",
				From: regexp.MustCompile(`\b(XYZ-\d+)\b`),
				To:   "[$1](https://example.com/$1)",
			}},
			source:   "Reverted ~~XYZ-1~~ in favor of XYZ-2.\n",
			expected: "Reverted ~~[XYZ-1](https://example.com/XYZ-1)~~ in favor of [XYZ-2](https://example.com/XYZ-2).\n",
		},
		{
			// GFM table: rule fires on text inside table cells (plain text children
			// of TableCell nodes), but not on cells containing only a code span.
			name: "replacement_inside_table",
			rules: []Rule{{
				Name: "ticket",
				From: regexp.MustCompile(`\b(XYZ-\d+)\b`),
				To:   "[$1](https://example.com/$1)",
			}},
			source: lines(
				"| ticket  | note     |",
				"| ------- | -------- |",
				"| XYZ-1   | fix bug  |",
				"| XYZ-2   | `XYZ-3`  |",
			),
			expected: lines(
				"| ticket  | note     |",
				"| ------- | -------- |",
				"| [XYZ-1](https://example.com/XYZ-1)   | fix bug  |",
				"| [XYZ-2](https://example.com/XYZ-2)   | `XYZ-3`  |",
			),
		},
		{
			// Idempotent: running the same rule twice should yield identical output
			// because the link created on the first pass is skipped on the second.
			name: "idempotent_second_pass",
			rules: []Rule{
				{
					Name: "ticket_pass1",
					From: regexp.MustCompile(`\b(XYZ-\d+)\b`),
					To:   "[$1](https://example.com/$1)",
				},
				{
					Name: "ticket_pass2",
					From: regexp.MustCompile(`\b(XYZ-\d+)\b`),
					To:   "[$1](https://example.com/$1)",
				},
			},
			source:   "Ref XYZ-9.\n",
			expected: "Ref [XYZ-9](https://example.com/XYZ-9).\n",
		},
		{
			// Realistic multi-rule release-notes doc. Shows several rules composing
			// over a document that mixes headings, lists, code, and an existing link.
			name: "multirule_realistic_readme",
			rules: []Rule{
				{
					Name:     "jira",
					From:     regexp.MustCompile(`\b(PROJ-\d+)\b`),
					To:       "[$1](https://company.atlassian.net/browse/$1)",
					Priority: 0,
				},
				{
					Name:     "gh_issue",
					From:     regexp.MustCompile(`\B#(\d+)\b`),
					To:       "[#$1](https://github.com/owner/repo/issues/$1)",
					Priority: 1,
				},
				{
					Name:     "cve",
					From:     regexp.MustCompile(`\b(CVE-\d{4}-\d{4,})\b`),
					To:       "[$1](https://nvd.nist.gov/vuln/detail/$1)",
					Priority: 2,
				},
			},
			source: lines(
				"# Release 2.0",
				"",
				"- Addressed CVE-2024-12345 (tracked in PROJ-100).",
				"- Closed #42 and #43.",
				"- Backport of [PROJ-7](https://company.atlassian.net/browse/PROJ-7) stays untouched.",
				"",
				"```",
				"PROJ-999 inside a code block is untouched",
				"```",
				"",
				"See PROJ-101 for follow-up.",
			),
			expected: lines(
				"# Release 2.0",
				"",
				"- Addressed [CVE-2024-12345](https://nvd.nist.gov/vuln/detail/CVE-2024-12345) (tracked in [PROJ-100](https://company.atlassian.net/browse/PROJ-100)).",
				"- Closed [#42](https://github.com/owner/repo/issues/42) and [#43](https://github.com/owner/repo/issues/43).",
				"- Backport of [PROJ-7](https://company.atlassian.net/browse/PROJ-7) stays untouched.",
				"",
				"```",
				"PROJ-999 inside a code block is untouched",
				"```",
				"",
				"See [PROJ-101](https://company.atlassian.net/browse/PROJ-101) for follow-up.",
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Apply([]byte(tt.source), tt.rules)
			if err != nil {
				t.Fatal(err)
			}
			if string(result) != tt.expected {
				t.Errorf("got:\n%s\nwant:\n%s", result, tt.expected)
			}
		})
	}
}

func TestMergeAdjacentSegments(t *testing.T) {
	seg := func(start, stop int) text.Segment {
		return text.Segment{Start: start, Stop: stop}
	}
	tests := []struct {
		name  string
		input []text.Segment
		want  []text.Segment
	}{
		{
			name:  "empty",
			input: nil,
			want:  nil,
		},
		{
			name:  "single",
			input: []text.Segment{seg(0, 10)},
			want:  []text.Segment{seg(0, 10)},
		},
		{
			name:  "contiguous_merges",
			input: []text.Segment{seg(0, 5), seg(5, 10)},
			want:  []text.Segment{seg(0, 10)},
		},
		{
			name:  "non_contiguous_preserved",
			input: []text.Segment{seg(0, 5), seg(7, 10)},
			want:  []text.Segment{seg(0, 5), seg(7, 10)},
		},
		{
			name:  "chain_of_contiguous",
			input: []text.Segment{seg(0, 3), seg(3, 6), seg(6, 9)},
			want:  []text.Segment{seg(0, 9)},
		},
		{
			name:  "mixed",
			input: []text.Segment{seg(0, 3), seg(3, 6), seg(10, 12), seg(12, 15)},
			want:  []text.Segment{seg(0, 6), seg(10, 15)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mergeAdjacentSegments(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
