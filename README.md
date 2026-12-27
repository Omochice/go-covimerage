# go-covimerage

Turn the `:profile` output of Vim and Neovim into a Cobertura XML coverage report.

This is a reimplementation of [covimerage](https://github.com/Vimjas/covimerage) in Go.

## Installation

```bash
go install github.com/omochice/go-covimerage/cmd/go-covimerage@latest
```

Or run it with Nix:

```bash
nix run github:Omochice/go-covimerage -- help
```

## Usage

Run the following at the root of your plugin.
Profiling has to start before the scripts are loaded, so pass it with `--cmd`.

```bash
vim --cmd 'profile start profile.txt' \
  --cmd "profile! file $PWD/autoload/*" \
  --cmd "profile! file $PWD/plugin/*" \
  -S test.vim -c 'qall!'

go-covimerage write-coverage profile.txt
go-covimerage xml
```

The report is written to `coverage.xml`.
`write-coverage` also accepts several profiles, and adds up their hits.

See `go-covimerage write-coverage --help` and `go-covimerage xml --help` for the options.

## Limitations

- The body of a heredoc (`let x =<< END`) is reported as not executed, because Vim and Neovim record no count for it.
- Functions defined with `:execute` are not counted.
- Branch coverage is not measured.

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md).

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
