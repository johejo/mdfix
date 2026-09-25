# mdfix

Apply regex-based rewrite rules to Markdown, safely.

`mdfix` applies user-defined regex replacements only to plain text in Markdown.
Code blocks, inline code, links, images, and raw HTML are left untouched, so repetitive edits like linking ticket IDs or normalizing terminology won't corrupt code samples or existing links.
Rules are declared in YAML and applied in a deterministic order.

## Usage

Original text

```md
The issue is described in XYZ-1234.
```

Define a rule

```yaml
rules:
  ticket_link:
    from: '\b(XYZ-\d+)\b'
    to: '[$1](https://example.com/$1)'
```

Fix

```
mdfix -c rules.yaml foo.md
```

Result

```markdown
The issue is described in [XYZ-1234](https://example.com/XYZ-1234).
```

## CLI Usage

```
mdfix -c rules.yaml [options] [file]
```

| Argument / Flag | Description |
|---|---|
| `file` | Input Markdown file. If omitted or `-`, reads from stdin. |
| `-c` | Path to the rule config file. |
| `-w` | Overwrite the input file in-place. Without this flag, output goes to stdout. |
| `-version` | Print the version and exit. No rule config is required. |

## Behavior

- Rules are applied in priority order (lower values first). Rules with the same priority are applied in lexicographic order by rule name.
- Each rule sees the result of the previous rule.
- Text inside links, code blocks, and inline code is not matched.

## Rule Config Reference

```yaml
rules:
  <rule_name>:
    from: '<regex pattern>'  # Regex with explicit capture groups. No automatic boundary insertion.
    to: '<replacement>'      # Replacement string. Use $1, $2, ... for capture groups.
    priority: <number>       # Optional. Default: 0. Lower values are applied first. Same priority is ordered lexicographically by rule name.
```
