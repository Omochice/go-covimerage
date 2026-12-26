package parser

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Parser parses Vim profile output files
type Parser struct {
	profiles []*Profile
}

// NewParser creates a new Parser instance
func NewParser() *Parser {
	return &Parser{
		profiles: make([]*Profile, 0),
	}
}

// extractScriptPath extracts the script path from a SCRIPT line
func (p *Parser) extractScriptPath(line string) string {
	return strings.TrimSpace(strings.TrimPrefix(line, "SCRIPT"))
}

// countedLinePattern matches a table row whose line was executed.
// The columns are matched by order instead of position, because their widths differ between Vim and Neovim and a count of six digits or more shifts the rest of the row.
var countedLinePattern = regexp.MustCompile(`^ {0,4}(\d+)( +)(\d+\.\d+)(?: +(\d+\.\d+))? ?(.*)$`)

// maxTotalTimeGap is the widest space between a count and a total time.
// A single time further to the right is a self time, printed after an empty total time column.
const maxTotalTimeGap = 3

func isTableHeader(line string) bool {
	return strings.HasPrefix(line, "count ")
}

// parseLineData parses a row of the execution table
func (p *Parser) parseLineData(line string, lineNumber int) *Line {
	match := countedLinePattern.FindStringSubmatch(line)
	if match == nil {
		return &Line{Number: lineNumber, Source: strings.TrimSpace(line)}
	}

	count, gap, first, second, source := match[1], match[2], match[3], match[4], match[5]
	result := &Line{
		Number: lineNumber,
		Count:  p.parseCount(count),
		Source: strings.TrimSpace(source),
	}

	switch {
	case second != "":
		result.TotalTime = p.parseTime(first)
		result.SelfTime = p.parseTime(second)
	case len(gap) <= maxTotalTimeGap:
		result.TotalTime = p.parseTime(first)
	default:
		result.SelfTime = p.parseTime(first)
	}

	return result
}

// parseTime parses a time string in seconds to Duration
func (p *Parser) parseTime(timeStr string) time.Duration {
	if timeStr == "" {
		return 0
	}

	seconds, err := strconv.ParseFloat(timeStr, 64)
	if err != nil {
		return 0
	}

	// Convert seconds to microseconds for better precision
	microseconds := int64(seconds * 1000000)
	return time.Duration(microseconds) * time.Microsecond
}

// parseCount parses a count string to int
func (p *Parser) parseCount(countStr string) int {
	countStr = strings.TrimSpace(countStr)
	if countStr == "" {
		return 0
	}

	count, err := strconv.Atoi(countStr)
	if err != nil {
		return 0
	}

	return count
}

// extractFunctionName extracts the function name from a FUNCTION line
func (p *Parser) extractFunctionName(line string) string {
	// Format: "FUNCTION  FuncName()" or "FUNCTION FuncName()"
	parts := strings.Fields(line)
	if len(parts) >= 2 {
		return parts[1]
	}
	return ""
}

// definitionPattern accepts both "path:10" and the older "path line 10"
var definitionPattern = regexp.MustCompile(`^(.*)(?::| line )(\d+)$`)

// parseFunctionDefinition parses the "Defined:" line
func (p *Parser) parseFunctionDefinition(line string) (string, int) {
	location := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "Defined:"))

	match := definitionPattern.FindStringSubmatch(location)
	if match == nil {
		return "", 0
	}

	lineNumber, err := strconv.Atoi(match[2])
	if err != nil {
		return "", 0
	}

	return match[1], lineNumber
}

// expandHome undoes the abbreviation of the home directory in a "Defined:" line.
// SCRIPT lines are never abbreviated, so the two paths would not match otherwise.
func expandHome(path string) string {
	rest, abbreviated := strings.CutPrefix(path, "~/")
	if !abbreviated {
		return path
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}

	return filepath.Join(home, rest)
}

// parseCalledCount parses the "Called N times" line
func (p *Parser) parseCalledCount(line string) int {
	// Format: "Called 2 times" or "Called 1 time"
	fields := strings.Fields(line)
	if len(fields) >= 2 {
		count, _ := strconv.Atoi(fields[1])
		return count
	}
	return 0
}

// parseFunctionTime parses time from "Total time:" or "Self time:" lines
// Format: "Total time:   0.000050" or " Self time:   0.000040"
func (p *Parser) parseFunctionTime(line string) time.Duration {
	// Remove prefix and get the time value
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "Total time:") {
		line = strings.TrimPrefix(line, "Total time:")
	} else if strings.HasPrefix(line, "Self time:") {
		line = strings.TrimPrefix(line, "Self time:")
	}

	timeStr := strings.TrimSpace(line)
	return p.parseTime(timeStr)
}

// Parse parses a complete Vim profile from a reader
func (p *Parser) Parse(reader io.Reader) (*Profile, error) {
	profile := &Profile{
		Scripts:   make(map[string]*Script),
		Functions: make([]*Function, 0),
	}

	var script *Script
	var function *Function
	inTable := false
	lineNumber := 0

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()

		switch {
		case inTable && line == "":
			// A blank source line is printed as padding, so only the end of a section is truly empty.
			script, function, inTable = nil, nil, false
		case inTable:
			lineNumber++
			row := p.parseLineData(line, lineNumber)
			if function != nil {
				function.Lines = append(function.Lines, *row)
			} else {
				script.Lines[lineNumber] = row
			}
		case strings.HasPrefix(line, "SCRIPT  "):
			script = &Script{
				Path:      p.extractScriptPath(line),
				Lines:     make(map[int]*Line),
				Functions: make(map[string]*Function),
			}
			profile.Scripts[script.Path] = script
		case strings.HasPrefix(line, "FUNCTION  "):
			function = &Function{
				Name:  p.extractFunctionName(line),
				Lines: make([]Line, 0),
			}
			profile.Functions = append(profile.Functions, function)
		case script == nil && function == nil:
			continue
		case isTableHeader(line):
			inTable = true
			lineNumber = 0
		case function != nil:
			p.parseFunctionMetadata(function, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return profile, nil
}

// parseFunctionMetadata parses a line between a FUNCTION line and its table
func (p *Parser) parseFunctionMetadata(function *Function, line string) {
	switch metadata := strings.TrimSpace(line); {
	case strings.HasPrefix(metadata, "Defined:"):
		path, startLine := p.parseFunctionDefinition(metadata)
		function.Defined, function.StartLine = expandHome(path), startLine
	case strings.HasPrefix(metadata, "Called"):
		function.Count = p.parseCalledCount(metadata)
	case strings.HasPrefix(metadata, "Total time:"):
		function.TotalTime = p.parseFunctionTime(metadata)
	case strings.HasPrefix(metadata, "Self time:"):
		function.SelfTime = p.parseFunctionTime(metadata)
	}
}

// ParseFile parses a Vim profile from a file
func (p *Parser) ParseFile(path string) (*Profile, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	return p.Parse(file)
}

// ParseString parses a Vim profile from a string
func (p *Parser) ParseString(content string) (*Profile, error) {
	return p.Parse(strings.NewReader(content))
}
