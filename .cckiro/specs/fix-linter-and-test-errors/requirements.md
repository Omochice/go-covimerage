# Requirements: Fix Linter and Test Errors

## Overview

Fix all errors that occur when running `devbox run check` and `devbox run test` commands.

## Current Issues

### 1. Linter Errors (errcheck)

The following 13 locations have unchecked error return values:

#### internal/coverage/writer_test.go

- Line 63: `os.Remove(tmpFile)` in defer statement
- Line 99: `os.Remove(tmpFile)` in defer statement
- Line 129: `os.Remove(tmpFile)` in defer statement

#### internal/parser/parser.go

- Line 441: `file.Close()` in defer statement

#### internal/parser/profile_parser_test.go

- Line 13: `file.Close()` in defer statement

#### internal/report/text.go

- Line 63: `fmt.Fprintf(writer, ...)` for header
- Line 65: `fmt.Fprintf(writer, ...)` for "Missing" column
- Line 67: `fmt.Fprintln(writer)` for newline
- Line 68: `fmt.Fprintln(writer, ...)` for separator
- Line 97: `fmt.Fprintf(writer, ...)` for coverage data
- Line 105: `fmt.Fprintln(writer)` for final newline

#### internal/report/xml.go

- Line 152: `writer.Write([]byte(xml.Header))`
- Line 164: `file.Close()` in defer statement

### 2. Test Failures

Two tests fail due to missing testdata files:

- `TestParser_Parse_SimpleProfile`: Cannot find `../../testdata/fixtures/simple.profile`
- `TestParser_ParseFile`: Cannot find `../../testdata/fixtures/simple.profile`

## Requirements

### R1: Error Handling

**MUST** properly handle all error return values to satisfy golangci-lint errcheck rules.

**Acceptance Criteria:**

- All 13 errcheck violations are resolved
- `devbox run check` completes with 0 issues
- Error handling follows Go best practices

### R2: Test Data Files

**MUST** ensure test files can locate required testdata fixtures.

**Acceptance Criteria:**

- `TestParser_Parse_SimpleProfile` passes
- `TestParser_ParseFile` passes
- All tests in `devbox run test` pass

### R3: Code Quality

**SHOULD** maintain existing code structure and functionality.

**Acceptance Criteria:**

- No behavioral changes to existing functionality
- All existing passing tests continue to pass
- Code follows project conventions from CLAUDE.md

### R4: Documentation

**SHOULD** add comments explaining WHY error handling approach was chosen where non-obvious.

**Acceptance Criteria:**

- Comments explain rationale for error handling decisions (e.g., why certain errors are logged vs. returned)

## Non-Requirements

- Refactoring unrelated code
- Adding new features
- Changing test structure beyond fixing the path issues
