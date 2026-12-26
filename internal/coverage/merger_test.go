package coverage

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/omochice/go-covimerage/internal/parser"
)

const (
	vimProfile    = "../../testdata/fixtures/vim-9.2.profile"
	neovimProfile = "../../testdata/fixtures/nvim-0.13.profile"
	currentScript = "/home/user/project/autoload/current.vim"
)

func parseFixture(t *testing.T, path string) *parser.Profile {
	t.Helper()
	t.Setenv("HOME", "/home/user")
	profile, err := parser.NewParser().ParseFile(path)
	if err != nil {
		t.Fatalf("Failed to parse %s: %v", path, err)
	}
	return profile
}

func parseProfile(t *testing.T, content string) *parser.Profile {
	t.Helper()
	profile, err := parser.NewParser().ParseString(content)
	if err != nil {
		t.Fatalf("Failed to parse profile: %v", err)
	}
	return profile
}

func merge(t *testing.T, profiles ...*parser.Profile) *CoverageData {
	t.Helper()
	data, err := NewMerger(profiles).Merge()
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	return data
}

func assertLines(t *testing.T, sc *ScriptCoverage, executed map[int]int, missing []int) {
	t.Helper()
	if sc == nil {
		t.Fatal("Expected script coverage to exist")
	}
	if !maps.Equal(sc.ExecutedLines, executed) {
		t.Errorf("ExecutedLines = %v, want %v", sc.ExecutedLines, executed)
	}
	if !slices.Equal(sc.MissingLines, missing) {
		t.Errorf("MissingLines = %v, want %v", sc.MissingLines, missing)
	}
	if sc.CoveredLines != len(executed) {
		t.Errorf("CoveredLines = %d, want %d", sc.CoveredLines, len(executed))
	}
	if want := len(executed) + len(missing); sc.TotalLines != want {
		t.Errorf("TotalLines = %d, want %d", sc.TotalLines, want)
	}
}

// Lines of testdata/fixtures/current.vim that never ran: the end of s:choose, the body of s:unused and the body of the last if.
var currentMissing = []int{19, 20, 21, 22, 26, 35}

func currentExecuted(runs int) map[int]int {
	perRun := map[int]int{
		2: 1, 3: 1, 5: 1, 6: 1,
		8: 1, 9: 2, 10: 2, 12: 2, 13: 2, 16: 2, 17: 2,
		25: 1, 29: 1, 30: 1, 31: 100001, 32: 100000, 34: 1,
	}
	for line := range perRun {
		perRun[line] *= runs
	}
	return perRun
}

func TestMerger_Merge_CountsExecutableLinesOfRealProfiles(t *testing.T) {
	for _, path := range []string{vimProfile, neovimProfile} {
		t.Run(path, func(t *testing.T) {
			data := merge(t, parseFixture(t, path))
			assertLines(t, data.Scripts[currentScript], currentExecuted(1), currentMissing)
		})
	}
}

func TestMerger_Merge_AddsCountsOfProfiles(t *testing.T) {
	data := merge(t, parseFixture(t, vimProfile), parseFixture(t, neovimProfile))
	assertLines(t, data.Scripts[currentScript], currentExecuted(2), currentMissing)
}

func TestMerger_Merge_CoversLineExecutedInAnyProfile(t *testing.T) {
	first := parseProfile(t, `SCRIPT  /a.vim
Sourced 1 time

count  total (s)   self (s)
    1              0.000001 if g:x
    1              0.000001   echo 1
                            else
                              echo 2
                            endif
`)
	second := parseProfile(t, `SCRIPT  /a.vim
Sourced 1 time

count  total (s)   self (s)
    1              0.000001 if g:x
                              echo 1
    1              0.000001 else
    1              0.000001   echo 2
    1              0.000001 endif
`)
	assertLines(t, merge(t, first).Scripts["/a.vim"], map[int]int{1: 1, 2: 1}, []int{3, 4})
	assertLines(t, merge(t, first, second).Scripts["/a.vim"], map[int]int{1: 2, 2: 1, 3: 1, 4: 1}, nil)
}

func TestMerger_Merge_ReportsBodyOfUncalledFunctionAsMissing(t *testing.T) {
	profile := parseProfile(t, `SCRIPT  /a.vim
Sourced 1 time

count  total (s)   self (s)
    1              0.000001 function Unused()
                              return 1
                            endfunction
`)
	assertLines(t, merge(t, profile).Scripts["/a.vim"], map[int]int{1: 1}, []int{2})
}

func TestMerger_Merge_IgnoresFunctionThatDoesNotMatchItsScript(t *testing.T) {
	profile := parseProfile(t, `SCRIPT  /a.vim
Sourced 1 time

count  total (s)   self (s)
    1              0.000001 execute "function Generated()\n return 1\n endfunction"
                            function Unused()
                              echo 1
                            endfunction

FUNCTION  Generated()
    Defined: /a.vim:1
Called 5 times

count  total (s)   self (s)
    5              0.000001  return 1
`)
	merger := NewMerger([]*parser.Profile{profile})
	data, err := merger.Merge()
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	assertLines(t, data.Scripts["/a.vim"], map[int]int{1: 1}, []int{2, 3})
	if got := merger.UnmappedFunctions(); !slices.Equal(got, []string{"Generated()"}) {
		t.Errorf("UnmappedFunctions = %v, want [Generated()]", got)
	}
}

func TestMerger_Merge_EmptyProfiles(t *testing.T) {
	if data := merge(t); len(data.Scripts) != 0 {
		t.Errorf("Expected 0 scripts, got %d", len(data.Scripts))
	}
}

func TestMerger_WithSourceFilter(t *testing.T) {
	profile := &parser.Profile{
		Scripts: map[string]*parser.Script{
			"/path/to/included.vim": {Path: "/path/to/included.vim"},
			"/other/excluded.vim":   {Path: "/other/excluded.vim"},
		},
	}

	merger := NewMerger([]*parser.Profile{profile})
	merger.SetSourceFilter([]string{"/path/to"})
	data, err := merger.Merge()
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if got := slices.Collect(maps.Keys(data.Scripts)); !slices.Equal(got, []string{"/path/to/included.vim"}) {
		t.Errorf("Scripts = %v, want only /path/to/included.vim", got)
	}
}

func TestWriter_WriteCoverage_AppendAddsToTheSameScript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "coverage")
	for _, profile := range []string{vimProfile, neovimProfile} {
		data := merge(t, parseFixture(t, profile))
		if err := NewWriter(data).WriteCoverage(path, true); err != nil {
			t.Fatalf("Failed to write coverage: %v", err)
		}
	}

	data, err := LoadCoverageData(path)
	if err != nil {
		t.Fatalf("Failed to load coverage: %v", err)
	}
	assertLines(t, data.Scripts[currentScript], currentExecuted(2), currentMissing)
}
