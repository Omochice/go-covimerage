package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/omochice/go-covimerage/internal/coverage"
	"github.com/omochice/go-covimerage/internal/report"
)

// xmlCommand implements the xml command
func xmlCommand(args []string) error {
	fs := flag.NewFlagSet("xml", flag.ExitOnError)
	dataFile := fs.String("data-file", ".coverage", "Coverage data file to read")
	output := fs.String("output", "coverage.xml", "Output report file")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument: %s", fs.Arg(0))
	}

	data, err := coverage.LoadCoverageData(*dataFile)
	if err != nil {
		return fmt.Errorf("failed to load coverage data: %w", err)
	}

	baseDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get the working directory: %w", err)
	}

	if err := report.NewXMLReporter(data, baseDir).WriteToFile(*output); err != nil {
		return fmt.Errorf("failed to write XML report: %w", err)
	}

	fmt.Printf("XML report written to %s\n", *output)
	return nil
}
