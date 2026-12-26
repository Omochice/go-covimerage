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
