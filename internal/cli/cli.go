package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	asciilang "github.com/hangarbay/ascii.lang"
	"github.com/hangarbay/ascii.lang/internal/lint"
	"github.com/hangarbay/ascii.lang/internal/skill"
	"github.com/hangarbay/ascii.lang/internal/version"
)

const (
	exitClean    = 0
	exitFindings = 1
	exitFailure  = 2
)

const usage = `ascii validates ASCII-lang specifications and serves the language rules.

Usage:
  ascii <command> [options]

Commands:
  validate [path...]   validate specifications from ascii/ or explicit paths
  spec                 print the ASCII-lang specification
  rules                print the condensed rules checklist
  skill install        install the bundled skills for every detected agent
  help                 print this help

Validate options:
  --strict             treat warnings as failures
  --json               print findings as one JSON document
  --codes              list finding codes, layers, and default severities

Global options:
  -h, --help           print this help
  -v, --version        print the version
`

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return exitClean
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitClean
	case "-v", "--version", "version":
		fmt.Fprintf(stdout, "ascii %s\n", version.Version)
		return exitClean
	case "validate":
		return runValidate(args[1:], stdout, stderr)
	case "spec":
		return runServe(asciilang.Spec, stdout, stderr)
	case "rules":
		return runServe(asciilang.Rules, stdout, stderr)
	case "skill":
		return runSkill(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "ascii: unknown command %q\n\n%s", args[0], usage)
		return exitFailure
	}
}

func runServe(load func() []byte, stdout, stderr io.Writer) int {
	data := load()
	if len(data) == 0 {
		fmt.Fprintf(stderr, "ascii: embedded content is unavailable\n")
		return exitFailure
	}
	if _, err := stdout.Write(data); err != nil {
		fmt.Fprintf(stderr, "ascii: %v\n", err)
		return exitFailure
	}
	return exitClean
}

type validateOptions struct {
	paths  []string
	strict bool
	json   bool
	codes  bool
}

func runValidate(args []string, stdout, stderr io.Writer) int {
	options, err := parseValidate(args)
	if err != nil {
		fmt.Fprintf(stderr, "ascii: %v\n\n%s", err, usage)
		return exitFailure
	}
	if options.codes {
		return printCodes(stdout)
	}
	findings, err := lint.Lint(options.paths)
	if err != nil {
		fmt.Fprintf(stderr, "ascii: %v\n", err)
		return exitFailure
	}
	if options.json {
		if err := writeJSON(stdout, findings); err != nil {
			fmt.Fprintf(stderr, "ascii: %v\n", err)
			return exitFailure
		}
	} else {
		for _, finding := range findings {
			fmt.Fprintln(stdout, finding.String())
		}
	}
	return exitCode(findings, options.strict)
}

func parseValidate(args []string) (validateOptions, error) {
	var options validateOptions
	for _, arg := range args {
		switch {
		case arg == "--strict":
			options.strict = true
		case arg == "--json":
			options.json = true
		case arg == "--codes":
			options.codes = true
		case strings.HasPrefix(arg, "-"):
			return options, fmt.Errorf("unknown flag %q", arg)
		default:
			options.paths = append(options.paths, arg)
		}
	}
	return options, nil
}

func exitCode(findings []lint.Finding, strict bool) int {
	for _, finding := range findings {
		if finding.Severity == lint.SeverityError {
			return exitFindings
		}
	}
	if strict {
		if len(findings) > 0 {
			return exitFindings
		}
	}
	return exitClean
}

type jsonReport struct {
	Version  string           `json:"version"`
	Findings []lint.Finding   `json:"findings"`
	Summary  jsonReportCounts `json:"summary"`
}

type jsonReportCounts struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
}

func writeJSON(w io.Writer, findings []lint.Finding) error {
	report := jsonReport{Version: version.Version, Findings: findings}
	if report.Findings == nil {
		report.Findings = []lint.Finding{}
	}
	for _, finding := range findings {
		if finding.Severity == lint.SeverityError {
			report.Summary.Errors++
			continue
		}
		report.Summary.Warnings++
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

func printCodes(w io.Writer) int {
	fmt.Fprintln(w, "CODE\tLAYER\tSEVERITY\tSUMMARY")
	for _, rule := range lint.Codes() {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", rule.Code, rule.Layer, rule.Severity, rule.Summary)
	}
	return exitClean
}

func runSkill(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "install" {
		fmt.Fprintf(stderr, "ascii: skill expects 'install'\n\n%s", usage)
		return exitFailure
	}
	return runSkillInstall(args[1:], stdout, stderr)
}

func runSkillInstall(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		fmt.Fprintf(stderr, "ascii: skill install takes no arguments\n\n%s", usage)
		return exitFailure
	}
	targets := skill.Detect()
	if len(targets) == 0 {
		fmt.Fprintf(stderr, "ascii: %v\n", skill.ErrNoTargets)
		return exitFailure
	}
	for _, target := range targets {
		if err := skill.Install(target.Directory); err != nil {
			fmt.Fprintf(stderr, "ascii: %v\n", err)
			return exitFailure
		}
		fmt.Fprintf(stdout, "installed %d skills for %s in %s\n", len(skill.Names), target.Agent, target.Directory)
	}
	return exitClean
}
