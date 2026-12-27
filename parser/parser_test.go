package parser

import (
	"strings"
	"testing"
)

func TestParseScriptHeader(t *testing.T) {
	input := `SCRIPT  /path/to/script.vim
Sourced 1 time
Total time:   0.000100
 Self time:   0.000080`

	profile, err := Parse(strings.NewReader(input))

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	script := profile.Scripts["/path/to/script.vim"]
	if script == nil {
		t.Fatal("Expected script to be non-nil")
	}
	if script.Path != "/path/to/script.vim" {
		t.Errorf("Expected path /path/to/script.vim, got %s", script.Path)
	}
}

func TestParseScriptHeader_MultipleSourced(t *testing.T) {
	input := `SCRIPT  /path/to/script.vim
Sourced 5 times
Total time:   0.000500
 Self time:   0.000400`

	profile, err := Parse(strings.NewReader(input))

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	script := profile.Scripts["/path/to/script.vim"]
	if script == nil {
		t.Fatal("Expected script to be non-nil")
	}
	if script.Path != "/path/to/script.vim" {
		t.Errorf("Expected path /path/to/script.vim, got %s", script.Path)
	}
}

func TestExtractScriptPath(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"SCRIPT  /path/to/script.vim", "/path/to/script.vim"},
		{"SCRIPT /another/path.vim", "/another/path.vim"},
		{"SCRIPT  ~/user/script.vim", "~/user/script.vim"},
		{"SCRIPT  /path with space/script.vim", "/path with space/script.vim"},
	}

	for _, tt := range tests {
		result := extractScriptPath(tt.input)
		if result != tt.expected {
			t.Errorf("extractScriptPath(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
