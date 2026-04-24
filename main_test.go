package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunStdout(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-c", "testdata/rules.yaml"}, strings.NewReader("See XYZ-1234.\n"), &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	expected := "See [XYZ-1234](https://example.com/XYZ-1234).\n"
	if stdout.String() != expected {
		t.Errorf("got %q, want %q", stdout.String(), expected)
	}
}

func TestRunFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	dir := t.TempDir()
	input := filepath.Join(dir, "input.md")
	if err := os.WriteFile(input, []byte("See XYZ-1234.\n"), 0644); err != nil {
		t.Fatal(err)
	}

	err := run([]string{"-c", "testdata/rules.yaml", input}, nil, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	expected := "See [XYZ-1234](https://example.com/XYZ-1234).\n"
	if stdout.String() != expected {
		t.Errorf("got %q, want %q", stdout.String(), expected)
	}
}

func TestRunInPlace(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.md")
	if err := os.WriteFile(input, []byte("See XYZ-1234.\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	err := run([]string{"-c", "testdata/rules.yaml", "-w", input}, nil, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "" {
		t.Errorf("expected no stdout, got %q", stdout.String())
	}

	data, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	expected := "See [XYZ-1234](https://example.com/XYZ-1234).\n"
	if string(data) != expected {
		t.Errorf("file content = %q, want %q", data, expected)
	}
}

func TestRunMissingConfig(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{}, strings.NewReader(""), &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing -c")
	}
}

func TestRunInPlaceStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-c", "testdata/rules.yaml", "-w"}, strings.NewReader(""), &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for -w without file")
	}
}

func TestRunStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-c", "testdata/rules.yaml", "-"}, strings.NewReader("XYZ-9999\n"), &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	expected := "[XYZ-9999](https://example.com/XYZ-9999)\n"
	if stdout.String() != expected {
		t.Errorf("got %q, want %q", stdout.String(), expected)
	}
}
