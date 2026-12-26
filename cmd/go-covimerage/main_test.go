package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"

	"github.com/omochice/go-covimerage/internal/report"
)

func readReport(t *testing.T, path string) report.Coverage {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to read report: %v", err)
	}
	var coverage report.Coverage
	if err := xml.Unmarshal(content, &coverage); err != nil {
		t.Fatalf("Failed to parse report: %v", err)
	}
	return coverage
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("../../testdata/fixtures", name))
	if err != nil {
		t.Fatalf("Failed to locate fixture: %v", err)
	}
	return path
}

func TestRun_XML_ReportsProfilesOfBothEditors(t *testing.T) {
	profiles := []string{fixture(t, "vim-9.2.profile"), fixture(t, "nvim-0.13.profile")}
	t.Setenv("HOME", "/home/user")
	t.Chdir(t.TempDir())

	if err := run(append([]string{"write-coverage"}, profiles...)); err != nil {
		t.Fatalf("write-coverage failed: %v", err)
	}
	if err := run([]string{"xml"}); err != nil {
		t.Fatalf("xml failed: %v", err)
	}

	coverage := readReport(t, "coverage.xml")
	if coverage.LinesCovered != 17 || coverage.LinesValid != 23 {
		t.Errorf("Lines = %d/%d, want 17/23", coverage.LinesCovered, coverage.LinesValid)
	}
}

func TestRun_XML_UsesGivenFiles(t *testing.T) {
	profile := fixture(t, "simple.profile")
	t.Chdir(t.TempDir())

	if err := run([]string{"write-coverage", "--data-file=data.json", profile}); err != nil {
		t.Fatalf("write-coverage failed: %v", err)
	}
	if err := run([]string{"xml", "--data-file=data.json", "--output=report.xml"}); err != nil {
		t.Fatalf("xml failed: %v", err)
	}

	readReport(t, "report.xml")
}

func TestRun_XML_FailsWithoutCoverageData(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := run([]string{"xml"}); err == nil {
		t.Error("Expected an error without coverage data")
	}
	if _, err := os.Stat("coverage.xml"); err == nil {
		t.Error("Expected no report to be written")
	}
}
