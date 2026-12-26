# Implementation Plan: Fix Linter and Test Errors

## Overview

This document outlines the step-by-step implementation plan for fixing errcheck violations and test failures.

## Implementation Strategy

Use a general-purpose subagent to implement all fixes based on the requirements and design documents.

## Implementation Tasks

### Task 1: Fix errcheck violations in test files

**Files to modify:**

- `internal/coverage/writer_test.go` (lines 63, 99, 129)
- `internal/parser/profile_parser_test.go` (line 13)

**Actions:**

- Add `// Ignore error in test cleanup` comments to suppress errcheck warnings
- Alternative: Use blank identifier `_ = os.Remove(tmpFile)` or `_ = file.Close()`

### Task 2: Fix errcheck violations in production code - parser

**Files to modify:**

- `internal/parser/parser.go` (line 441)

**Actions:**

- Replace `defer file.Close()` with proper error handling in a closure
- Consider the context and decide whether to log or return the error

### Task 3: Fix errcheck violations in text reporter

**Files to modify:**

- `internal/report/text.go` (lines 63, 65, 67, 68, 97, 105)

**Actions:**

- Check return values from all `fmt.Fprintf` and `fmt.Fprintln` calls
- Return errors immediately when write operations fail
- Update function signatures if needed to propagate errors

### Task 4: Fix errcheck violations in XML reporter

**Files to modify:**

- `internal/report/xml.go` (lines 152, 164)

**Actions:**

- Check `writer.Write()` error at line 152
- Handle `file.Close()` error at line 164 with appropriate error handling

### Task 5: Create testdata fixture

**Files to create:**

- `testdata/fixtures/simple.profile`

**Actions:**

- Create directory structure if it doesn't exist
- Create a minimal valid Vim profile file with:
    - A SCRIPT section header
    - Sample script execution data
    - Proper formatting matching the parser's expectations

### Task 6: Validation

**Actions:**

- Run `devbox run check` and verify 0 issues
- Run `devbox run test` and verify all tests pass
- Verify no behavioral changes to existing functionality

## Subagent Instructions

The subagent should:

1. Read the requirements.md and design.md files in `.cckiro/specs/fix-linter-and-test-errors/`
2. Read each file that needs modification to understand the context
3. Implement the fixes following the design decisions
4. For the testdata file, examine existing tests to understand the expected format
5. Run validation commands after implementation
6. Report any issues or deviations from the plan

## Expected Outcomes

- All 13 errcheck violations resolved
- All tests pass
- `devbox run check` reports 0 issues
- `devbox run test` reports all tests passing
- No functional changes to existing code

## Rollback Plan

If implementation causes issues:

1. Revert commits using git
2. Review design decisions
3. Adjust approach and re-implement
