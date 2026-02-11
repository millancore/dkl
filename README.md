# dkl

A better `docker ps` -- colorized, compact, and terminal-aware.

`dkl` wraps `docker ps` and renders container info in a clean table that fits your terminal, with color-coded states and simplified port mappings.

## Features

- **Color-coded states** -- green for running, red for exited, yellow for paused/restarting
- **Terminal-aware columns** -- automatically shrinks columns to fit your terminal width
- **Simplified ports** -- strips duplicate IPv6 bindings and protocol suffixes (`0.0.0.0:8080->80/tcp` stays readable)
- **Compact mode** -- show only the essentials: id, name, state, ports
- **Custom columns** -- pick exactly which columns to display
- **Detail view** -- vertical layout showing full info per container
- **Passthrough** -- any unknown flags are forwarded directly to `docker ps`

## Installation

### From source

```sh
go install github.com/millancore/dkl@latest
```

### Build locally

```sh
git clone https://github.com/millancore/dkl.git
cd dkl
go build -o dkl .
```

## Usage

```
dkl [options] [docker ps flags...]
```

### Options

| Flag | Description |
|---|---|
| `--compact`, `-c` | Show only id, name, state, and ports |
| `--col=COL1,COL2` | Show only specific columns |
| `--detail`, `-d` | Vertical layout with full details per container |
| `--help`, `-h` | Show help |

### Available columns

`id`, `name`, `image`, `state`, `status`, `ports`, `command`, `networks`

Default: `id`, `name`, `image`, `state`, `status`, `ports`

### Examples

```sh
# Default table view
dkl

# Compact view
dkl -c

# Only specific columns
dkl --col=id,name,ports

# Detail view
dkl --detail

# Detail view with selected fields
dkl -d --col=ports,command

# Include stopped containers (flag passed to docker)
dkl -a

# Filter containers (flag passed to docker)
dkl --filter name=redis
```

## Requirements

- Go 1.25+ (build)
- Docker CLI available in `$PATH`

## License

MIT
