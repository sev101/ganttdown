# Contributing to Ganttdown

Thanks for your interest in contributing! Ganttdown is an open-source project and we welcome contributions of all kinds.

## Ways to Contribute

- **Bug reports**: Found something broken? [Open an issue](https://github.com/sev101/ganttdown/issues/new) with steps to reproduce.
- **Feature requests**: Have an idea? [Start a discussion](https://github.com/sev101/ganttdown/discussions) or open an issue.
- **Pull requests**: Bug fixes, improvements, and new features are welcome.
- **Documentation**: Typo fixes, better examples, or clearer explanations — every bit helps.

## Getting Started

### Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- Git

### Setup

```bash
git clone https://github.com/sev101/ganttdown.git
cd ganttdown
go build -o ganttdown ./cmd/ganttdown
```

### Running Tests

```bash
go test ./...
```

### Building

```bash
# Development build
go build -o ganttdown ./cmd/ganttdown

# Or use Make
make build
```

## Pull Request Guidelines

1. **Fork the repo** and create your branch from `main`.
2. **Keep changes focused** — one feature or fix per PR.
3. **Test your changes** — make sure existing tests pass and add tests for new functionality.
4. **Follow existing code style** — match the patterns you see in the codebase.
5. **Write a clear PR description** — explain what changed and why.

## Reporting Bugs

When filing an issue, please include:

- Your OS and architecture (e.g., macOS arm64, Linux amd64)
- Ganttdown version (`ganttdown --version`)
- The input markdown file (or a minimal reproduction)
- The expected vs actual output
- Any error messages

## Code of Conduct

Be kind and respectful. We're all here to build something useful.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
