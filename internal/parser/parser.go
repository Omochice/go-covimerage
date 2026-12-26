package parser

import (
	"bufio"
	"io"
	"os"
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
	// Format: "SCRIPT  /path/to/script.vim" or "SCRIPT /path/to/script.vim"
	parts := strings.Fields(line)
	if len(parts) >= 2 {
		return parts[1]
	}
	return ""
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

// parseFunctionDefinition parses the "Defined:" line
// Format: "    Defined: /path/to/file.vim line 10"
func (p *Parser) parseFunctionDefinition(line string) (string, int) {
	// Remove leading spaces and "Defined:" prefix
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "Defined:")
	line = strings.TrimSpace(line)

	// Split by " line "
	parts := strings.Split(line, " line ")
	if len(parts) != 2 {
		return "", 0
	}

	path := strings.TrimSpace(parts[0])
	lineNum, _ := strconv.Atoi(strings.TrimSpace(parts[1]))

	return path, lineNum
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

	scanner := bufio.NewScanner(reader)
	var currentScript *Script
	var currentFunction *Function
	var inScriptLines bool
	var inFunctionLines bool
	scriptLineNum := 0
	functionLineNum := 0

	for scanner.Scan() {
		line := scanner.Text()

		// Check for SCRIPT section
		if strings.HasPrefix(line, "SCRIPT") {
			// Save previous script if exists
			if currentScript != nil {
				profile.Scripts[currentScript.Path] = currentScript
			}

			// Start new script
			currentScript = &Script{
				Path:      p.extractScriptPath(line),
				Lines:     make(map[int]*Line),
				Functions: make(map[string]*Function),
			}
			inScriptLines = false
			inFunctionLines = false
			scriptLineNum = 0
			continue
		}

		// Check for FUNCTION section
		if strings.HasPrefix(line, "FUNCTION") {
			// Save previous function if exists
			if currentFunction != nil {
				profile.Functions = append(profile.Functions, currentFunction)
			}

			// Start new function
			currentFunction = &Function{
				Name:  p.extractFunctionName(line),
				Lines: make([]Line, 0),
			}
			inScriptLines = false
			inFunctionLines = false
			functionLineNum = 0
			continue
		}

		// Process SCRIPT section
		if currentScript != nil && currentFunction == nil {
			// Skip metadata lines
			if strings.HasPrefix(line, "Sourced") ||
				strings.HasPrefix(line, "Total time:") ||
				strings.Contains(line, "Self time:") {
				continue
			}

			// Check for line data header
			if isTableHeader(line) {
				inScriptLines = true
				continue
			}

			// Parse script lines
			if inScriptLines && strings.TrimSpace(line) != "" {
				scriptLineNum++
				currentScript.Lines[scriptLineNum] = p.parseLineData(line, scriptLineNum)
			}
		}

		// Process FUNCTION section
		if currentFunction != nil {
			// Parse "Defined:" line
			if strings.Contains(line, "Defined:") {
				currentFunction.Defined, currentFunction.StartLine = p.parseFunctionDefinition(line)
				continue
			}

			// Parse "Called N times" line
			if strings.HasPrefix(line, "Called") {
				currentFunction.Count = p.parseCalledCount(line)
				continue
			}

			// Parse "Total time:" line
			if strings.HasPrefix(line, "Total time:") {
				currentFunction.TotalTime = p.parseFunctionTime(line)
				continue
			}

			// Parse " Self time:" line
			if strings.Contains(line, "Self time:") {
				currentFunction.SelfTime = p.parseFunctionTime(line)
				continue
			}

			// Check for line data header
			if isTableHeader(line) {
				inFunctionLines = true
				continue
			}

			// Parse function lines
			if inFunctionLines && strings.TrimSpace(line) != "" {
				functionLineNum++
				currentFunction.Lines = append(currentFunction.Lines, *p.parseLineData(line, functionLineNum))
			}
		}
	}

	// Save last script
	if currentScript != nil {
		profile.Scripts[currentScript.Path] = currentScript
	}

	// Save last function
	if currentFunction != nil {
		profile.Functions = append(profile.Functions, currentFunction)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return profile, nil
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
