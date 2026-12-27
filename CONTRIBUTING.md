# Contributing

## Development

The Nix flake provides the tools.
Enter the environment with `nix develop`, or allow it once with `direnv allow`.

```bash
go test ./...    # Run the tests
nix fmt          # Format the files
nix flake check  # Run everything that CI runs
```

## Pull requests

- Add tests for the behavior you change.
- Write commit messages in the [Conventional Commits](https://www.conventionalcommits.org/) format.
