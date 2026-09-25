package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

// version can be set at build time with -ldflags "-X main.version=...".
var version string

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "mdfix:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("mdfix", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		configPath  string
		inPlace     bool
		showVersion bool
	)
	fs.StringVar(&configPath, "c", "", "path to rule config YAML file")
	fs.BoolVar(&inPlace, "w", false, "overwrite input file in-place")
	fs.BoolVar(&showVersion, "version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if showVersion {
		_, err := fmt.Fprintln(stdout, buildVersion())
		return err
	}

	if configPath == "" {
		return fmt.Errorf("-c flag is required")
	}

	filePath := fs.Arg(0)

	if inPlace && (filePath == "" || filePath == "-") {
		return fmt.Errorf("-w requires a file argument")
	}

	rules, err := LoadRules(configPath)
	if err != nil {
		return err
	}

	var source []byte
	if filePath == "" || filePath == "-" {
		source, err = io.ReadAll(stdin)
	} else {
		source, err = os.ReadFile(filePath)
	}
	if err != nil {
		return fmt.Errorf("reading input: %w", err)
	}

	result, err := Apply(source, rules)
	if err != nil {
		return fmt.Errorf("applying rules: %w", err)
	}

	if inPlace {
		info, err := os.Stat(filePath)
		if err != nil {
			return fmt.Errorf("stat: %w", err)
		}
		if err := os.WriteFile(filePath, result, info.Mode()); err != nil {
			return fmt.Errorf("writing file: %w", err)
		}
	} else {
		if _, err := stdout.Write(result); err != nil {
			return fmt.Errorf("writing output: %w", err)
		}
	}

	return nil
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return "(unknown)"
}
