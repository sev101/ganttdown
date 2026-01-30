// Package main provides the CLI entry point for Ganttdown.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ganttdown/ganttdown/internal/parser"
	"github.com/ganttdown/ganttdown/internal/renderer"
	"github.com/ganttdown/ganttdown/internal/scheduler"
	"github.com/spf13/cobra"
)

var (
	version = "0.1.0"

	// CLI flags
	inputFile  string
	outputFile string
	format     string
	verbose    bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "ganttdown [file]",
		Short: "Generate Gantt charts from markdown task lists",
		Long: `Ganttdown is a lightweight CLI tool that generates Gantt charts from
GitHub-Flavored Markdown task lists.

Examples:
  # Generate SVG from a markdown file
  ganttdown tasks.md > chart.svg

  # Read from stdin
  cat tasks.md | ganttdown > chart.svg

  # Specify input and output files
  ganttdown -f tasks.md -o chart.svg

  # Verbose mode for debugging
  ganttdown -v tasks.md`,
		Version: version,
		Args:    cobra.MaximumNArgs(1),
		RunE:    run,
	}

	// Define flags
	rootCmd.Flags().StringVarP(&inputFile, "file", "f", "", "Input markdown file (or use stdin)")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file (default: stdout)")
	rootCmd.Flags().StringVar(&format, "format", "svg", "Output format: svg")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show parsing warnings and statistics")

	// Execute
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	// Determine input source
	var input io.Reader

	// Check for positional argument first
	if len(args) > 0 {
		inputFile = args[0]
	}

	if inputFile != "" {
		// Read from file
		f, err := os.Open(inputFile)
		if err != nil {
			return fmt.Errorf("failed to open input file: %w", err)
		}
		defer f.Close()
		input = f

		if verbose {
			fmt.Fprintf(os.Stderr, "Reading from: %s\n", inputFile)
		}
	} else {
		// Check if stdin has data
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) != 0 {
			return fmt.Errorf("no input provided. Use -f <file>, provide a positional argument, or pipe data to stdin")
		}
		input = os.Stdin

		if verbose {
			fmt.Fprintf(os.Stderr, "Reading from: stdin\n")
		}
	}

	// Parse input
	p := parser.New()
	p.Verbose = verbose

	project, err := p.Parse(input)
	if err != nil {
		return fmt.Errorf("parse error: %w", err)
	}

	// Print parser warnings
	if verbose && p.HasWarnings() {
		fmt.Fprintln(os.Stderr, "\nParser warnings:")
		for _, warning := range p.Warnings {
			fmt.Fprintf(os.Stderr, "  - %s\n", warning)
		}
	}

	// Validate project
	sched := scheduler.New(project)
	result := sched.Validate()

	if !result.IsValid() {
		fmt.Fprintln(os.Stderr, "\nValidation errors:")
		for _, e := range result.Errors {
			fmt.Fprintf(os.Stderr, "  - %s\n", e.Error())
		}
		return fmt.Errorf("validation failed with %d error(s)", len(result.Errors))
	}

	// Print validation warnings
	if verbose && len(result.Warnings) > 0 {
		fmt.Fprintln(os.Stderr, "\nValidation warnings:")
		for _, warning := range result.Warnings {
			fmt.Fprintf(os.Stderr, "  - %s\n", warning)
		}
	}

	// Print statistics
	if verbose {
		fmt.Fprintln(os.Stderr, "\nStatistics:")
		fmt.Fprintf(os.Stderr, "  - Sections: %d\n", len(project.Sections))
		fmt.Fprintf(os.Stderr, "  - Total tasks: %d\n", project.TotalTasks())
		fmt.Fprintf(os.Stderr, "  - Completed: %d\n", project.CompletedTasks())
		start, end := project.DateRange()
		fmt.Fprintf(os.Stderr, "  - Date range: %s to %s\n",
			start.Format("2006-01-02"), end.Format("2006-01-02"))
	}

	// Determine output destination
	var output io.Writer

	if outputFile != "" {
		f, err := os.Create(outputFile)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer f.Close()
		output = f

		if verbose {
			fmt.Fprintf(os.Stderr, "\nWriting to: %s\n", outputFile)
		}
	} else {
		output = os.Stdout
	}

	// Render output
	format = strings.ToLower(format)
	switch format {
	case "svg":
		r := renderer.NewSVGRenderer()
		if err := r.Render(output, project); err != nil {
			return fmt.Errorf("render error: %w", err)
		}
	default:
		return fmt.Errorf("unsupported format: %s (supported: svg)", format)
	}

	if verbose {
		fmt.Fprintln(os.Stderr, "\nDone!")
	}

	return nil
}
