# go-covimerage

Generate code coverage information for Vim scripts.

This is a Go reimplementation of [covimerage](https://github.com/Vimjas/covimerage), providing a fast, standalone binary for coverage analysis of Vim script code.

## Features

- ✅ Parse Vim profile output (`:profile`)
- ✅ Generate coverage data in JSON format
- ✅ Merge multiple profile files
- ✅ Text and XML (Cobertura) report generation
- ✅ Fast, single-binary distribution
- ✅ No Python dependencies

## Installation

```bash
go install github.com/omochice/go-covimerage/cmd/go-covimerage@latest
```

Or build from source:

```bash
git clone https://github.com/omochice/go-covimerage
cd go-covimerage
go build ./cmd/go-covimerage
```

Or run it with Nix:

```bash
nix run github:Omochice/go-covimerage -- help
```

## Usage

### Basic Workflow

1. Generate Vim profile output:

```vim
:profile start profile.txt
:profile! file */path/to/*.vim
" Run your tests here
:qall!
```

2. Generate coverage data:

```bash
go-covimerage write-coverage profile.txt
```

This creates a `.coverage` file containing coverage information.

3. Generate a Cobertura XML report:

```bash
go-covimerage xml
```

### Commands

#### write-coverage

Parse Vim profile files and generate coverage data.

```bash
# Basic usage
go-covimerage write-coverage profile.txt

# Multiple profile files
go-covimerage write-coverage profile1.txt profile2.txt

# Custom output file
go-covimerage write-coverage --data-file=my-coverage.json profile.txt

# Append to existing coverage
go-covimerage write-coverage --append profile.txt
```

**Options:**

- `--data-file` - Output file path (default: `.coverage`)
- `--append` - Append to existing coverage data

#### xml

Write a Cobertura XML report from coverage data.
Files below the working directory are named relative to it, so run the command at the root of your repository.

```bash
# Read .coverage and write coverage.xml
go-covimerage xml

# Custom files
go-covimerage xml --data-file=my-coverage.json --output=report.xml
```

**Options:**

- `--data-file` - Coverage data file to read (default: `.coverage`)
- `--output` - Output file path (default: `coverage.xml`)

### Counted Lines

Every line counts as executable except blank lines, comments and block ends such as `endif`.
A continued line shares the hits of the statement it belongs to.

The body of a heredoc (`let x =<< END`) is reported as not executed, because Vim and Neovim do not record counts for it.

## Development

The development environment is a Nix flake.
Enter it with `nix develop`, or let direnv load it through `.envrc`.

```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/parser/

# Format the repository
nix fmt

# Build the binary into ./result
nix build

# Run every check that CI runs, including the tests and linters
nix flake check
```

### Project Structure

```text
go-covimerage/
├── cmd/go-covimerage/     # CLI entry point
├── internal/
│   ├── parser/            # Vim profile parser
│   ├── coverage/          # Coverage data generation
│   └── report/            # Report generators (text, XML)
├── testdata/              # Test fixtures
└── flake.nix              # Development environment, checks and package
```

## Implementation Status

**Completed:**

- ✅ Vim profile parser
- ✅ Coverage data generation and merging
- ✅ JSON coverage writer
- ✅ Text report generator
- ✅ XML (Cobertura) report generator
- ✅ CLI with `write-coverage` and `xml` commands

**Future Work:**

- ⏳ `run` command (wrap Vim execution with profiling)
- ⏳ `report` command (generate text reports from coverage data)
- ⏳ Configuration file support
- ⏳ Advanced filtering and source mapping

## Contributing

This project follows Test-Driven Development (TDD) with red-green-refactor cycles. All contributions should:

1. Include tests for new functionality
2. Follow Go best practices and idioms
3. Use conventional commit messages
4. Maintain >80% test coverage

## License

[zlib](./LICENSE)

<details>
    <summary>The original covimerage license is as follows:</summary>

<https://github.com/Vimjas/covimerage/blob/51e59b232015fe5fb8ea87da4098aaefab1c9631/LICENSE>

```txt
Copyright 2017 Daniel Hahler

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
of the Software, and to permit persons to whom the Software is furnished to do
so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

</details>
