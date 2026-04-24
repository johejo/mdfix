package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRules(t *testing.T) {
	rules, err := LoadRules("testdata/rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(rules))
	}
	r := rules[0]
	if r.Name != "ticket_link" {
		t.Errorf("name = %q, want %q", r.Name, "ticket_link")
	}
	if r.Priority != 0 {
		t.Errorf("priority = %d, want 0", r.Priority)
	}
	if r.From == nil {
		t.Fatal("From regexp is nil")
	}
	if r.To != "[$1](https://example.com/$1)" {
		t.Errorf("To = %q", r.To)
	}
}

func TestLoadRulesSortOrder(t *testing.T) {
	yaml := `rules:
  charlie:
    from: 'c'
    to: 'C'
    priority: 1
  alpha:
    from: 'a'
    to: 'A'
    priority: 0
  bravo:
    from: 'b'
    to: 'B'
    priority: 0
`
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	rules, err := LoadRules(path)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"alpha", "bravo", "charlie"}
	for i, name := range expected {
		if rules[i].Name != name {
			t.Errorf("rules[%d].Name = %q, want %q", i, rules[i].Name, name)
		}
	}
}

func TestLoadRulesInvalidRegex(t *testing.T) {
	yaml := `rules:
  bad:
    from: '[invalid'
    to: 'x'
`
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadRules(path)
	if err == nil {
		t.Fatal("expected error for invalid regex")
	}
}

func TestLoadRulesMissingFrom(t *testing.T) {
	yaml := `rules:
  bad:
    to: 'x'
`
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadRules(path)
	if err == nil {
		t.Fatal("expected error for missing from")
	}
}
