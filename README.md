# go-covimerage

Turn the `:profile` output of Vim and Neovim into code coverage of Vim scripts.

go-covimerage is a reimplementation of [covimerage](https://github.com/Vimjas/covimerage) in Go.
It is a single binary that needs no Python, and it writes Cobertura XML that coverage tools such as [octocov](https://github.com/k1LoW/octocov) can read.

## Installation

With the Go toolchain:

```bash
go install github.com/omochice/go-covimerage/cmd/go-covimerage@latest
```

With Nix, without installing:

```bash
nix run github:Omochice/go-covimerage -- help
```

## Usage

Run the following at the root of your plugin.

First, record a profile while your scripts or tests run.
Profiling has to start before the scripts are loaded, so pass it with `--cmd`.
The `!` after `profile` is required, because without it the lines inside functions are not recorded.

```bash
vim --cmd 'profile start profile.txt' \
  --cmd "profile! file $PWD/autoload/*" \
  --cmd "profile! file $PWD/plugin/*" \
  -S test.vim -c 'qall!'
```

Next, convert the profile into coverage data, and the coverage data into a report.

```bash
go-covimerage write-coverage profile.txt
go-covimerage xml
```

This leaves the coverage data in `.coverage` and the report in `coverage.xml`.

### Combining profiles

Hits of the same line are added up when several profiles are given, for example one from Vim and one from Neovim.

```bash
go-covimerage write-coverage vim.txt nvim.txt
```

Use `--append` to add to coverage data that already exists.

```bash
go-covimerage write-coverage --append another.txt
```

### Reporting with octocov

Point octocov at the report in `.octocov.yml`.

```yaml
coverage:
  paths:
    - coverage.xml
```

## Commands

Options come before the profile files.

### write-coverage

`go-covimerage write-coverage [options] <profile>...` reads profiles and writes coverage data as JSON.

| Option        | Default     | Description                                   |
| ------------- | ----------- | --------------------------------------------- |
| `--data-file` | `.coverage` | File to write the coverage data to            |
| `--append`    | `false`     | Add to the data file instead of replacing it  |

### xml

`go-covimerage xml [options]` reads coverage data and writes a Cobertura XML report.
Files below the working directory are named relative to it, and other files keep their absolute path.

| Option        | Default        | Description                         |
| ------------- | -------------- | ----------------------------------- |
| `--data-file` | `.coverage`    | File to read the coverage data from |
| `--output`    | `coverage.xml` | File to write the report to         |

## How lines are counted

Every line is executable except blank lines, comments, and lines that end a block, such as `endif` and `endfunction`.
A continuation line has the same hits as the first line of its statement.

The body of a heredoc (`let x =<< END`) is reported as not executed, because Vim and Neovim record no count for it.

A function whose lines cannot be found in its script, such as one defined with `:execute`, is left out, and `write-coverage` prints a warning for it.

Branch coverage is not measured, because the profile has no information about it.

## Development

The Nix flake provides the tools.
Enter the environment with `nix develop`, or allow it once with `direnv allow`.

```bash
go test ./...    # Run the tests
nix fmt          # Format the files
nix flake check  # Run everything that CI runs
```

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
