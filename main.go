package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/mojomast/immunussy/pkg/immune"
)

func main() {
	var (
		journalDir = flag.String("journal-dir", ".anxiety-log", "Directory containing anxiety journal YAML files")
		outputFile = flag.String("output", "IMMUNE-REPORT.md", "Output report file path")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: immune [options]\n")
		fmt.Fprintf(os.Stderr, "\nImmune analyzes anxiety journal entries and produces an immunology-inspired report.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	entries, err := immune.ParseEntries(*journalDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing entries: %v\n", err)
		os.Exit(1)
	}

	report := immune.Analyze(entries)
	markdown := immune.RenderMarkdown(report)

	if err := os.WriteFile(*outputFile, []byte(markdown), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing report: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Report written to %s (%d entries analyzed)\n", *outputFile, len(entries))
}
