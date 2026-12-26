package report

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/omochice/go-covimerage/internal/coverage"
)

func TestXMLReporter_Generate(t *testing.T) {
	coverageData := &coverage.CoverageData{
		Scripts: map[string]*coverage.ScriptCoverage{
			"/path/to/script.vim": {
				Path:          "/path/to/script.vim",
				ExecutedLines: map[int]int{1: 5, 2: 3, 4: 2},
				MissingLines:  []int{3, 5},
				TotalLines:    5,
				CoveredLines:  3,
			},
		},
		Version: "1.0",
	}

	reporter := NewXMLReporter(coverageData, "")
	var buf bytes.Buffer
	err := reporter.Generate(&buf)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	output := buf.String()

	// Check that output is valid XML
	if !strings.HasPrefix(output, "<?xml") {
		t.Error("Expected output to start with XML declaration")
	}

	// Verify it can be parsed
	var result interface{}
	if err := xml.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("Failed to parse XML: %v", err)
	}
}

func TestXMLReporter_Generate_CoberturaFormat(t *testing.T) {
	coverageData := &coverage.CoverageData{
		Scripts: map[string]*coverage.ScriptCoverage{
			"/path/to/script.vim": {
				Path:          "/path/to/script.vim",
				ExecutedLines: map[int]int{1: 5, 2: 3},
				MissingLines:  []int{3},
				TotalLines:    3,
				CoveredLines:  2,
			},
		},
		Version: "1.0",
	}

	reporter := NewXMLReporter(coverageData, "")
	var buf bytes.Buffer
	err := reporter.Generate(&buf)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	output := buf.String()

	// Check for Cobertura XML elements
	if !strings.Contains(output, "<coverage") {
		t.Error("Expected output to contain <coverage> element")
	}
	if !strings.Contains(output, "line-rate") {
		t.Error("Expected output to contain line-rate attribute")
	}
}

func TestXMLReporter_WriteToFile(t *testing.T) {
	coverageData := &coverage.CoverageData{
		Scripts: map[string]*coverage.ScriptCoverage{
			"/path/to/script.vim": {
				Path:          "/path/to/script.vim",
				ExecutedLines: map[int]int{1: 5},
				TotalLines:    5,
				CoveredLines:  1,
			},
		},
		Version: "1.0",
	}

	tmpFile := filepath.Join(t.TempDir(), "coverage.xml")

	reporter := NewXMLReporter(coverageData, "")
	err := reporter.WriteToFile(tmpFile)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if _, err := os.Stat(tmpFile); err != nil {
		t.Errorf("Expected report file to exist: %v", err)
	}
}

func generateReport(t *testing.T, data *coverage.CoverageData, baseDir string) Coverage {
	t.Helper()
	var buf bytes.Buffer
	if err := NewXMLReporter(data, baseDir).Generate(&buf); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	var report Coverage
	if err := xml.Unmarshal(buf.Bytes(), &report); err != nil {
		t.Fatalf("Failed to parse XML: %v", err)
	}
	return report
}

func TestXMLReporter_Generate_ListsEachLineOnceInOrder(t *testing.T) {
	report := generateReport(t, &coverage.CoverageData{
		Scripts: map[string]*coverage.ScriptCoverage{
			"/a.vim": {
				Path:          "/a.vim",
				ExecutedLines: map[int]int{1: 5, 3: 0, 4: 2},
				MissingLines:  []int{2, 3},
			},
		},
	}, "")

	want := []Line{{Number: 1, Hits: 5}, {Number: 2}, {Number: 3}, {Number: 4, Hits: 2}}
	if got := report.Packages[0].Classes[0].Lines; !slices.Equal(got, want) {
		t.Errorf("Lines = %v, want %v", got, want)
	}
}

func TestXMLReporter_Generate_NamesFilesRelativeToBaseDir(t *testing.T) {
	project := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(project, link); err != nil {
		t.Fatalf("Failed to create symlink: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "a.vim"), nil, 0o600); err != nil {
		t.Fatalf("Failed to create script: %v", err)
	}

	tests := []struct {
		name    string
		path    string
		baseDir string
		want    string
	}{
		{"below", "/project/autoload/a.vim", "/project", "autoload/a.vim"},
		{"outside", "/other/a.vim", "/project", "/other/a.vim"},
		{"sibling with the same prefix", "/project2/a.vim", "/project", "/project2/a.vim"},
		{"no base directory", "/project/a.vim", "", "/project/a.vim"},
		{"base directory reached through a symlink", filepath.Join(project, "a.vim"), link, "a.vim"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := generateReport(t, &coverage.CoverageData{
				Scripts: map[string]*coverage.ScriptCoverage{tt.path: {Path: tt.path}},
			}, tt.baseDir)
			if got := report.Packages[0].Classes[0].Filename; got != tt.want {
				t.Errorf("Filename = %q, want %q", got, tt.want)
			}
		})
	}
}
