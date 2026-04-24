package main

import (
	"cmp"
	"fmt"
	"os"
	"regexp"
	"slices"

	"github.com/goccy/go-yaml"
)

type RuleConfig struct {
	Rules map[string]RuleDefinition `yaml:"rules"`
}

type RuleDefinition struct {
	From     string `yaml:"from"`
	To       string `yaml:"to"`
	Priority int    `yaml:"priority"`
}

type Rule struct {
	Name     string
	From     *regexp.Regexp
	To       string
	Priority int
}

func LoadRules(path string) ([]Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg RuleConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	rules := make([]Rule, 0, len(cfg.Rules))
	for name, def := range cfg.Rules {
		if def.From == "" {
			return nil, fmt.Errorf("rule %q: missing 'from' field", name)
		}
		re, err := regexp.Compile(def.From)
		if err != nil {
			return nil, fmt.Errorf("rule %q: invalid regex: %w", name, err)
		}
		rules = append(rules, Rule{
			Name:     name,
			From:     re,
			To:       def.To,
			Priority: def.Priority,
		})
	}

	slices.SortFunc(rules, func(a, b Rule) int {
		if c := cmp.Compare(a.Priority, b.Priority); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})

	return rules, nil
}
