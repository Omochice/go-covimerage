# Design: Fix Linter and Test Errors

## Overview

This design document describes the approach to fix errcheck linter violations and test data path issues.

## Design Principles

1. Follow Go best practices for error handling
2. Maintain existing code behavior
3. Minimize code changes
4. Add comments only where error handling decisions are non-obvious

## Error Handling Strategy

### Defer Statement Errors

For `file.Close()` and `os.Remove()` in defer statements:

- **Test files**: Ignore errors (these are cleanup operations in tests)
- **Production code**: Check and handle appropriately based on context

### Formatter Errors (fmt.Fprintf, fmt.Fprintln)

In `internal/report/text.go`:

- These are output formatting operations to an `io.Writer`
- Check errors but continue processing (logging errors would be inappropriate for a report generator)
- Return accumulated errors at the end if needed

### Writer Errors

In `internal/report/xml.go`:

- `writer.Write()`: Check and return error immediately
- `file.Close()` in defer: Check and handle appropriately

## Detailed Design

### 1. internal/coverage/writer_test.go (Lines 63, 99, 129)

```go
// Current:
defer os.Remove(tmpFile)

// Design:
defer os.Remove(tmpFile) // Ignore error in test cleanup
```

**Rationale**: Test cleanup errors are not critical and would complicate test logic.

### 2. internal/parser/parser.go (Line 441)

```go
// Current:
defer file.Close()

// Design:
defer func() {
    if err := file.Close(); err != nil {
        // Log or handle error appropriately
    }
}()
```

**Rationale**: File close errors in production code should be handled, but defer context requires a closure.

### 3. internal/parser/profile_parser_test.go (Line 13)

```go
// Current:
defer file.Close()

// Design:
defer file.Close() // Ignore error in test
```

**Rationale**: Same as writer_test.go - test cleanup.

### 4. internal/report/text.go (Lines 63, 65, 67, 68, 97, 105)

```go
// Design approach:
// Check each fmt.Fprintf/Fprintln error and return early if write fails
if _, err := fmt.Fprintf(writer, ...); err != nil {
    return err
}
```

**Rationale**: Write failures should stop report generation and return error to caller.

### 5. internal/report/xml.go (Lines 152, 164)

```go
// Line 152:
if _, err := writer.Write([]byte(xml.Header)); err != nil {
    return err
}

// Line 164:
defer func() {
    if err := file.Close(); err != nil {
        // Handle close error
    }
}()
```

**Rationale**: Same as text.go - write failures should propagate.

## Test Data Path Fix

### Problem

Tests use relative path `../../testdata/fixtures/simple.profile` which fails depending on working directory.

### Solution Options

1. **Create the missing testdata structure**: Add the directory and sample file
2. **Fix the path**: Use a more reliable path resolution method
3. **Inline test data**: Embed test data directly in the test

### Chosen Solution: Option 1 - Create testdata structure

**Rationale**:

- Keeps tests focused on behavior, not data setup
- Allows reusing test fixtures across tests
- Follows Go convention for testdata directories

### Implementation

1. Check if `testdata/fixtures/` directory exists at project root
2. If not, create it
3. Create a minimal `simple.profile` fixture file with valid Vim profile format

## File Changes Summary

| File                                   | Lines                   | Change Type                    |
| -------------------------------------- | ----------------------- | ------------------------------ |
| internal/coverage/writer_test.go       | 63, 99, 129             | Add comment to ignore error    |
| internal/parser/parser.go              | 441                     | Add error handling closure     |
| internal/parser/profile_parser_test.go | 13                      | Add comment to ignore error    |
| internal/report/text.go                | 63, 65, 67, 68, 97, 105 | Check and return errors        |
| internal/report/xml.go                 | 152, 164                | Check and return/handle errors |
| testdata/fixtures/simple.profile       | N/A                     | Create new file                |

## Validation

After implementation:

1. Run `devbox run check` - should report 0 issues
2. Run `devbox run test` - all tests should pass
3. Verify no behavioral changes to existing functionality
