package coverage

import (
	"regexp"
	"strings"

	"github.com/omochice/go-covimerage/parser"
)

var (
	// A block end that ran is excluded as well, because one that did not run has no count and the total would depend on the run.
	nonExecutablePattern = regexp.MustCompile(`^\s*("|end|$)`)

	// Vim joins these lines, including the comments between them, into the line above.
	continuationPattern = regexp.MustCompile(`^\s*(\\|"\\ )`)
)

func isExecutable(source string) bool {
	return !nonExecutablePattern.MatchString(source)
}

// scriptMapper collects execution counts on the lines of one script
type scriptMapper struct {
	lines  []parser.Line
	heads  map[int]int // Line number -> first line of the statement it belongs to
	counts map[int]int // First line of a statement -> execution count
}

func newScriptMapper(script *parser.Script) *scriptMapper {
	m := &scriptMapper{
		lines:  script.Lines,
		heads:  make(map[int]int, len(script.Lines)),
		counts: make(map[int]int, len(script.Lines)),
	}

	for _, line := range m.lines {
		number := line.Number
		if number > 1 && continuationPattern.MatchString(line.Source) {
			m.heads[number] = m.heads[number-1]
			continue
		}
		m.heads[number] = number
		m.counts[number] = line.Count
	}

	return m
}

// source returns the text of a line by its number, which starts at 1
func (m *scriptMapper) source(number int) string {
	return m.lines[number-1].Source
}

// addFunction adds the counts of a function defined in the script.
// It returns false and adds nothing when the script does not contain the lines of the function, as for one defined by :execute.
func (m *scriptMapper) addFunction(function *parser.Function) bool {
	counts := make(map[int]int, len(function.Lines))

	number := function.StartLine
	for _, line := range function.Lines {
		number = m.nextStatement(number)
		if number == 0 || !isSameStatement(m.source(number), line.Source) {
			return false
		}
		counts[number] = line.Count
	}

	for number, count := range counts {
		m.counts[number] += count
	}
	return true
}

// nextStatement returns the first line of the statement after the given line, or 0 at the end of the script
func (m *scriptMapper) nextStatement(number int) int {
	for next := number + 1; next <= len(m.lines); next++ {
		if m.heads[next] == next {
			return next
		}
	}
	return 0
}

// isSameStatement compares only the first line of a statement, because the rest of the joined line depends on how the editor joins it
func isSameStatement(head, joined string) bool {
	if head == "" {
		return joined == ""
	}
	return strings.HasPrefix(joined, head)
}

// hits returns the execution count of every executable line
func (m *scriptMapper) hits() map[int]int {
	hits := make(map[int]int)
	for _, line := range m.lines {
		head := m.heads[line.Number]
		if isExecutable(line.Source) && isExecutable(m.source(head)) {
			hits[line.Number] = m.counts[head]
		}
	}
	return hits
}
