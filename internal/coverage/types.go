package coverage

import (
	"maps"
	"slices"
)

// ScriptCoverage represents coverage for a single script
type ScriptCoverage struct {
	Path          string      `json:"path"`           // Path to the script file
	ExecutedLines map[int]int `json:"executed_lines"` // Line number -> execution count
	MissingLines  []int       `json:"missing_lines"`  // Lines not executed
	TotalLines    int         `json:"total_lines"`    // Total executable lines
	CoveredLines  int         `json:"covered_lines"`  // Lines executed at least once
}

// newScriptCoverage builds the coverage of a script from the hits of its executable lines
func newScriptCoverage(path string, hits map[int]int) *ScriptCoverage {
	sc := &ScriptCoverage{
		Path:          path,
		ExecutedLines: make(map[int]int),
		MissingLines:  []int{},
		TotalLines:    len(hits),
	}

	for line, count := range hits {
		if count > 0 {
			sc.ExecutedLines[line] = count
		} else {
			sc.MissingLines = append(sc.MissingLines, line)
		}
	}
	slices.Sort(sc.MissingLines)
	sc.CoveredLines = len(sc.ExecutedLines)

	return sc
}

// Hits returns the execution count of every executable line, 0 for a missing one
func (sc *ScriptCoverage) Hits() map[int]int {
	hits := make(map[int]int, len(sc.ExecutedLines)+len(sc.MissingLines))
	for _, line := range sc.MissingLines {
		hits[line] = 0
	}
	maps.Copy(hits, sc.ExecutedLines)
	return hits
}

// addHits adds the hits of a script to those of another run
func addHits(total, added map[int]int) map[int]int {
	if total == nil {
		return added
	}
	for line, count := range added {
		total[line] += count
	}
	return total
}

// CoveragePercentage calculates the coverage percentage for this script
func (sc *ScriptCoverage) CoveragePercentage() float64 {
	if sc.TotalLines == 0 {
		return 0.0
	}
	return (float64(sc.CoveredLines) / float64(sc.TotalLines)) * 100.0
}

// CoverageData represents coverage information for all scripts
type CoverageData struct {
	Scripts map[string]*ScriptCoverage `json:"scripts"` // Path -> Coverage
	Version string                     `json:"version"` // Format version
}

// OverallCoverage calculates overall coverage statistics
func (cd *CoverageData) OverallCoverage() (totalLines, coveredLines int, percentage float64) {
	for _, script := range cd.Scripts {
		totalLines += script.TotalLines
		coveredLines += script.CoveredLines
	}

	if totalLines == 0 {
		return 0, 0, 0.0
	}

	percentage = (float64(coveredLines) / float64(totalLines)) * 100.0
	return totalLines, coveredLines, percentage
}
