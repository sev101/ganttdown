# Ganttdown

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev)

A lightweight, open-source CLI tool that generates Gantt charts from GitHub-Flavored Markdown task lists. No GUI, no SaaS, no dependencies — just Markdown in, SVG out.

## Features

- **Markdown-native**: Uses familiar GFM task list syntax — no proprietary formats
- **Fast**: Sub-second execution for typical task lists
- **Lightweight**: Single binary, zero runtime dependencies
- **CLI-first**: Pipes, redirects, and scriptable for CI/CD automation
- **Flexible parsing**: Multiple date formats, assignee syntaxes, and field identifiers
- **Visual status**: Color-coded tasks (pending, in-progress, completed, overdue)
- **Dependency visualization**: Arrows showing task relationships
- **Today marker**: Vertical line highlighting the current date
- **Open source**: MIT licensed, free forever for the core CLI

## Installation

### Quick Install (macOS/Linux)

```bash
# One-line installer
curl -sSL \
  https://raw.githubusercontent.com/sev101/ganttdown/main/scripts/install.sh | bash
```

### Manual Download

Download the binary for your platform from [GitHub Releases](https://github.com/sev101/ganttdown/releases):

```bash
# macOS (Apple Silicon)
curl -L https://github.com/sev101/ganttdown/releases/latest/download/ganttdown-darwin-arm64 -o /usr/local/bin/ganttdown
chmod +x /usr/local/bin/ganttdown

# macOS (Intel)
curl -L https://github.com/sev101/ganttdown/releases/latest/download/ganttdown-darwin-amd64 -o /usr/local/bin/ganttdown
chmod +x /usr/local/bin/ganttdown

# Linux
curl -L https://github.com/sev101/ganttdown/releases/latest/download/ganttdown-linux-amd64 -o /usr/local/bin/ganttdown
chmod +x /usr/local/bin/ganttdown
```

### Go Install (requires Go 1.21+)

```bash
go install github.com/sev101/ganttdown/cmd/ganttdown@latest
```

### Build from Source

```bash
git clone https://github.com/sev101/ganttdown.git
cd ganttdown
make build
make install  # installs to /usr/local/bin
```

## Quick Start

Create a markdown file `tasks.md`:

```markdown
# Sprint Planning - Q1 2025

## Backend Tasks
- [ ] 1. Database schema migration | @alice | 2025-02-01 to 2025-02-05 | depends: none
- [ ] 2. API endpoint implementation | @bob | 2025-02-03 to 2025-02-10 | depends: 1
- [x] 3. Integration tests | @alice, @bob | 2025-02-08 to 2025-02-15 | depends: 2

## Frontend Tasks
- [ ] 4. Component library setup | @carol | 2025-02-01 to 2025-02-07 | depends: none
- [ ] 5. Dashboard implementation | @carol | 2025-02-08 to 2025-02-20 | depends: 2, 4
```

Generate a Gantt chart:

```bash
ganttdown tasks.md > chart.svg
```

## Input Format

Ganttdown uses an extended GFM task list format with flexible syntax:

```markdown
- [ ] ID. Description | @assignee | YYYY-MM-DD to YYYY-MM-DD | depends: IDs
```

### Fields

| Field | Format | Required | Example |
|-------|--------|----------|---------|
| Checkbox | `[ ]` or `[x]` | Yes | `- [x]` (completed) |
| Task ID | Number followed by `.` | Yes | `1.` |
| Description | Any text | Yes | `Database migration` |
| Assignee(s) | Multiple formats supported | No | See below |
| Date range | Multiple formats supported | Yes | See below |
| Dependencies | Multiple formats supported | No | See below |

### Flexible Assignee Formats

All of these work:

```markdown
| @alice                    # @-mention
| @alice, @bob              # Multiple @-mentions
| by: Alice                 # "by:" field
| assignee: Alice and Bob   # "and" separator
| owner: Alice/Bob          # "/" separator
| owners: Alice, Bob        # Comma separator
| who: Alice & Bob          # "&" separator
| responsible: Alice        # Alternative field name
```

### Flexible Date Formats

All of these work:

```markdown
| 2025-02-01 to 2025-02-05       # ISO format (YYYY-MM-DD)
| 2/1/2025 to 2/5/2025           # US format (M/D/YYYY)
| 1.2.2025 to 5.2.2025           # European format (D.M.YYYY)
| start: 2025-02-01 | end: 2025-02-05   # Separate start/end fields
| start: today | end: +5d        # Relative dates
| from: tomorrow | to: next week # Natural language
```

Supported relative dates:
- `today`, `tomorrow`, `yesterday`
- `+3d`, `+3days` (3 days from today)
- `+2w`, `+2weeks` (2 weeks from today)
- `next week`, `next month`

### Flexible Dependency Formats

All of these work:

```markdown
| depends: 1, 2, 3     # Standard format
| depends: none        # No dependencies
| after: 1             # Alternative keyword
| requires: 1, 2       # Alternative keyword
| blocked by: 1        # Alternative keyword
| waiting on: 1        # Alternative keyword
| needs: 1             # Alternative keyword
| depends: 1-3         # Range syntax (tasks 1, 2, 3)
| depends: 1 and 2     # "and" separator
```

### Sections

Use `## Heading` to group tasks into sections:

```markdown
## Backend Tasks
- [ ] 1. Task one | ...

## Frontend Tasks
- [ ] 2. Task two | ...
```

### Project Title

Use `# Heading` to set the project title:

```markdown
# My Project Timeline
```

## Usage

```bash
# File input, stdout output
ganttdown tasks.md > chart.svg

# Pipe input
cat tasks.md | ganttdown > chart.svg

# File input, file output
ganttdown -f tasks.md -o chart.svg

# Verbose mode for debugging
ganttdown -v tasks.md
```

### Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--file` | `-f` | Input markdown file |
| `--output` | `-o` | Output file (default: stdout) |
| `--format` | | Output format: svg (default: svg) |
| `--verbose` | `-v` | Show parsing warnings and statistics |
| `--help` | `-h` | Show help |
| `--version` | | Show version |

## Validation

Ganttdown validates your task list and reports errors for:

- Duplicate task IDs
- Missing dependencies (referencing non-existent task IDs)
- Circular dependencies
- Invalid date ranges (end before start)

Warnings are shown for:

- Tasks that start before their dependencies end

## Output

Currently supported output format:

- **SVG**: Scalable vector graphics, viewable in any browser

### SVG Output Features

- Project title header
- Section groupings with labels
- Task bars with duration labels
- **Color coding by status:**
  - Blue: Pending (not yet started)
  - Orange: In Progress (started but not completed)
  - Green: Completed
  - Red: Overdue (past end date, not completed)
- Timeline axis with date markers
- **Today marker**: Dashed vertical line showing current date
- **Dependency arrows**: Lines connecting dependent tasks
- Assignee annotations

## Example Output

For a project with tasks spanning multiple weeks, the generated SVG shows:

- Header with project title
- Sections with grouped tasks
- Task bars with color-coded status
- Arrows showing which tasks depend on others
- A "Today" marker line for timeline reference
- Week markers on the timeline

## Development

```bash
# Run tests
go test ./...

# Build
go build -o ganttdown ./cmd/ganttdown

# Run directly
go run ./cmd/ganttdown tasks.md

# Build for all platforms
make release
```

## Release

Releases are published automatically to [GitHub Releases](https://github.com/sev101/ganttdown/releases) when you push a version tag.

1. Create and push a tag (e.g. `v0.1.0`):
   ```bash
   git tag v0.1.0
   git push origin v0.1.0
   ```
2. The [Release workflow](.github/workflows/release.yml) runs: it builds binaries for darwin (arm64/amd64), linux (arm64/amd64), and windows (amd64), then creates a GitHub Release and uploads the assets.
3. Optionally edit the release notes in the GitHub Releases UI after the workflow completes.

The install script and manual download instructions use the **latest** release. For a specific version, users can download from the [Releases](https://github.com/sev101/ganttdown/releases) page or use a tag-specific URL (e.g. `.../releases/download/v0.1.0/ganttdown-darwin-arm64`).

## Roadmap

Ganttdown follows an **open-core** model: the core CLI is free and open source (MIT). Premium features will be available under a separate license in the future.

### Community (free, open source)

- ~~Dependency arrows~~ ✓
- ~~Today marker~~ ✓
- ~~Multiple date formats~~ ✓
- ~~Flexible field identifiers~~ ✓
- ~~Color coding (overdue, in-progress)~~ ✓
- Test suite
- Better error messages
- Milestones
- Task progress indicators

### Pro (coming soon)

Premium features for power users and teams — details and pricing TBA.

- Watch mode (auto-regenerate on file changes)
- Additional output formats (PNG, PDF, HTML)
- Custom theming and styling
- JSON/YAML input support
- CI/CD pipeline integration examples

Interested in Ganttdown Pro? [Star this repo](https://github.com/sev101/ganttdown) to stay updated, or [open a discussion](https://github.com/sev101/ganttdown/discussions) to share what features matter most to you.

## Contributing

Contributions are welcome! Whether it's bug reports, feature requests, or pull requests — all help is appreciated.

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on how to get started.

## License

This project is licensed under the [MIT License](LICENSE) — free for personal and commercial use.
