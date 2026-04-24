package main

import (
	"bytes"
	"slices"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

func parseMarkdown(source []byte) ast.Node {
	reader := text.NewReader(source)
	return goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser().Parse(reader)
}

func collectPlainTextSegments(doc ast.Node) ([]text.Segment, error) {
	var segments []text.Segment
	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.Kind() {
		case ast.KindCodeSpan, ast.KindCodeBlock, ast.KindFencedCodeBlock:
			return ast.WalkSkipChildren, nil
		case ast.KindLink, ast.KindAutoLink, ast.KindImage:
			return ast.WalkSkipChildren, nil
		case ast.KindHTMLBlock, ast.KindRawHTML:
			return ast.WalkSkipChildren, nil
		}
		if n.Kind() == ast.KindText {
			tn := n.(*ast.Text)
			segments = append(segments, tn.Segment)
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		return nil, err
	}
	return mergeAdjacentSegments(segments), nil
}

// mergeAdjacentSegments coalesces segments whose byte ranges are contiguous.
// Linkify can split a single run of plain text into multiple Text nodes even
// when no URL is present; merging restores cross-node matches for rule regexes.
// Relies on ast.Walk visiting nodes in document order so segments arrive
// sorted by Start offset.
func mergeAdjacentSegments(segments []text.Segment) []text.Segment {
	if len(segments) == 0 {
		return segments
	}
	merged := make([]text.Segment, 0, len(segments))
	merged = append(merged, segments[0])
	for _, seg := range segments[1:] {
		last := &merged[len(merged)-1]
		if seg.Start == last.Stop {
			last.Stop = seg.Stop
			continue
		}
		merged = append(merged, seg)
	}
	return merged
}

func applyRule(source []byte, segments []text.Segment, rule Rule) []byte {
	result := make([]byte, len(source))
	copy(result, source)

	to := []byte(rule.To)
	for i := len(segments) - 1; i >= 0; i-- {
		seg := segments[i]
		original := result[seg.Start:seg.Stop]
		replaced := rule.From.ReplaceAll(original, to)
		if !bytes.Equal(original, replaced) {
			result = splice(result, seg.Start, seg.Stop, replaced)
		}
	}
	return result
}

func splice(data []byte, start, stop int, replacement []byte) []byte {
	return slices.Concat(data[:start], replacement, data[stop:])
}

func Apply(source []byte, rules []Rule) ([]byte, error) {
	for _, rule := range rules {
		doc := parseMarkdown(source)
		segments, err := collectPlainTextSegments(doc)
		if err != nil {
			return nil, err
		}
		source = applyRule(source, segments, rule)
	}
	return source, nil
}
