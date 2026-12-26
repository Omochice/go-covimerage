package coverage

import (
	"strings"

	"github.com/omochice/go-covimerage/internal/parser"
)

// Merger merges multiple profiles into coverage data
type Merger struct {
	profiles     []*parser.Profile
	sourceFilter []string // Source filter paths
	unmapped     []string
}

// NewMerger creates a new Merger instance
func NewMerger(profiles []*parser.Profile) *Merger {
	return &Merger{
		profiles:     profiles,
		sourceFilter: []string{},
	}
}

// SetSourceFilter sets source path filters
func (m *Merger) SetSourceFilter(sources []string) {
	m.sourceFilter = sources
}

// Merge combines profiles and generates coverage data
func (m *Merger) Merge() (*CoverageData, error) {
	hits := make(map[string]map[int]int)
	m.unmapped = nil

	for _, profile := range m.profiles {
		mappers := make(map[string]*scriptMapper)
		for path, script := range profile.Scripts {
			if m.matchesSourceFilter(path) {
				mappers[path] = newScriptMapper(script)
			}
		}

		for _, function := range profile.Functions {
			mapper, profiled := mappers[function.Defined]
			if profiled && !mapper.addFunction(function) {
				m.unmapped = append(m.unmapped, function.Name)
			}
		}

		for path, mapper := range mappers {
			hits[path] = addHits(hits[path], mapper.hits())
		}
	}

	data := &CoverageData{
		Scripts: make(map[string]*ScriptCoverage, len(hits)),
		Version: "1.0",
	}
	for path, scriptHits := range hits {
		data.Scripts[path] = newScriptCoverage(path, scriptHits)
	}
	return data, nil
}

// matchesSourceFilter checks if a path matches the source filter
func (m *Merger) matchesSourceFilter(path string) bool {
	// If no filter is set, include everything
	if len(m.sourceFilter) == 0 {
		return true
	}

	// Check if path starts with any of the filter prefixes
	for _, filter := range m.sourceFilter {
		if strings.HasPrefix(path, filter) {
			return true
		}
	}

	return false
}

// UnmappedFunctions returns the names of functions whose lines could not be found in their script
func (m *Merger) UnmappedFunctions() []string {
	return m.unmapped
}
