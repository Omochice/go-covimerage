package parser

import (
	"os"
	"strings"
	"testing"
)

const currentScript = "/home/user/project/autoload/current.vim"

var currentFixtures = []string{
	"../../testdata/fixtures/vim-9.2.profile",
	"../../testdata/fixtures/nvim-0.13.profile",
}

func forEachCurrentProfile(t *testing.T, test func(t *testing.T, profile *Profile)) {
	t.Helper()
	for _, path := range currentFixtures {
		t.Run(path, func(t *testing.T) {
			t.Setenv("HOME", "/home/user")
			profile, err := NewParser().ParseFile(path)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			test(t, profile)
		})
	}
}

func readSourceLines(t *testing.T) []string {
	t.Helper()
	content, err := os.ReadFile("../../testdata/fixtures/current.vim")
	if err != nil {
		t.Fatalf("Failed to read script: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
}

func functionNamed(t *testing.T, profile *Profile, suffix string) *Function {
	t.Helper()
	for _, fn := range profile.Functions {
		if strings.HasSuffix(fn.Name, suffix) {
			return fn
		}
	}
	t.Fatalf("Expected function %s to exist", suffix)
	return nil
}

func TestParser_ParseFile_ReadsCountsOfFunctionLines(t *testing.T) {
	forEachCurrentProfile(t, func(t *testing.T, profile *Profile) {
		lines := functionNamed(t, profile, "_choose()").Lines
		if len(lines) == 0 {
			t.Fatal("Expected function to have lines")
		}
		if lines[0].Count != 2 {
			t.Errorf("Expected count 2, got %d", lines[0].Count)
		}
	})
}

func TestParser_ParseFile_KeepsScriptLinesAlignedWithSource(t *testing.T) {
	source := readSourceLines(t)
	forEachCurrentProfile(t, func(t *testing.T, profile *Profile) {
		script := profile.Scripts[currentScript]
		if script == nil {
			t.Fatal("Expected script to exist")
		}
		if len(script.Lines) != len(source) {
			t.Fatalf("Expected %d lines, got %d", len(source), len(script.Lines))
		}
		for i, want := range source {
			if got := script.Lines[i+1].Source; got != strings.TrimSpace(want) {
				t.Errorf("Line %d: source = %q, want %q", i+1, got, want)
			}
		}
	})
}

func TestParser_ParseFile_ReadsCountsWiderThanTheirColumn(t *testing.T) {
	forEachCurrentProfile(t, func(t *testing.T, profile *Profile) {
		if got := profile.Scripts[currentScript].Lines[31].Count; got != 100001 {
			t.Errorf("Expected count 100001, got %d", got)
		}
	})
}

func TestParser_ParseFile_IgnoresSortedFunctionTables(t *testing.T) {
	forEachCurrentProfile(t, func(t *testing.T, profile *Profile) {
		if len(profile.Functions) != 2 {
			t.Errorf("Expected 2 functions, got %d", len(profile.Functions))
		}
		if got := len(functionNamed(t, profile, "_choose()").Lines); got != 7 {
			t.Errorf("Expected 7 lines, got %d", got)
		}
	})
}

func TestParser_ParseFile_ResolvesWhereFunctionIsDefined(t *testing.T) {
	forEachCurrentProfile(t, func(t *testing.T, profile *Profile) {
		fn := functionNamed(t, profile, "_choose()")
		if fn.Defined != currentScript {
			t.Errorf("Defined = %q, want %q", fn.Defined, currentScript)
		}
		if fn.StartLine != 8 {
			t.Errorf("StartLine = %d, want 8", fn.StartLine)
		}
	})
}
