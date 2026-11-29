# kv9s

[![Go Report Card](https://goreportcard.com/badge/github.com/mohan-s-gopal/kv9s)](https://goreportcard.com/report/github.com/mohan-s-gopal/kv9s)
[![Release](https://img.shields.io/github/release/mohan-s-gopal/kv9s.svg)](https://github.com/mohan-s-gopal/kv9s/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**kv9s** is a k9s-style terminal UI for **Redis** and **Valkey** ("kv" for key-value). Browse keys, watch live server metrics and run commands from one keyboard-driven screen. It ships as a single static binary with no runtime dependencies.

![kv9s demo](assets/demo2.png)

> **Renamed from `redis-valkey-tui`.** The binary is now `kv9s` and the config lives in `~/.kv9s/`. An existing `~/.redis-valkey-tui/config.json` is still read until you save a new config. To migrate manually: `mkdir -p ~/.kv9s && cp ~/.redis-valkey-tui/config.json ~/.kv9s/`.

## Why use it

- **Works with Redis and Valkey.** It uses the standard Redis protocol, including TLS and cluster info.
- **One binary.** Download it and run it. There is nothing to install on the server.
- **Read-write or read-only.** Edit values, delete keys and change TTLs, or start with `-readonly` to look without touching anything.
- **Safe key browsing.** Keys are listed with `SCAN`, never `KEYS`.
- **Fast navigation.** Press `1`-`6` to switch views, and `/` to filter keys as you type.

## Features

| View | Key | What it does |
|------|-----|--------------|
| **Keys** | `1` | Browse keys, filter as you type, see type, TTL and memory use, inspect values (string, list, set, hash, zset), and edit, delete or set TTLs |
| **Info** | `2` | Server information and statistics |
| **Monitor** | `3` | Live metrics: clients, memory, ops/sec, hit/miss rate, command stats, slow log, cluster nodes |
| **CLI** | `4` | Run Redis/Valkey commands with history and scrollable output |
| **Config** | `5` | View, save, or reset the active configuration |
| **Help** | `6` | Keyboard shortcuts |

Other features:
- TLS/SSL with client certificates and a custom CA
- Read-only mode that also blocks write commands in the CLI view
- JSON config file, with command-line flags that override it
- Leveled logging to `~/.kv9s/logs/app.log`

## Quick start

### Install

**Download a binary** from the [releases page](https://github.com/mohan-s-gopal/kv9s/releases/latest). Archives are named `kv9s_<OS>_<arch>`, for example `kv9s_Darwin_arm64.tar.gz`. Windows builds are `.zip`.

```bash
# Example: macOS (Apple Silicon)
curl -L https://github.com/mohan-s-gopal/kv9s/releases/latest/download/kv9s_Darwin_arm64.tar.gz | tar xz
sudo mv kv9s /usr/local/bin/
```

Other platforms use the same URL pattern: `Linux_x86_64`, `Linux_arm64`, `Darwin_x86_64`, `Darwin_arm64`, and `Windows_x86_64` (a `.zip`).

**With Go 1.21+:**

```bash
go install github.com/mohan-s-gopal/kv9s@latest
```

**From source:**

```bash
git clone https://github.com/mohan-s-gopal/kv9s.git
cd kv9s
make build          # or: go build -o kv9s .
./kv9s
```

**With Docker:**

```bash
docker build -t kv9s .
# Reach a Redis/Valkey on the host (macOS/Windows):
docker run -it --rm kv9s ./kv9s -host host.docker.internal
```

### Run

```bash
kv9s                                          # localhost:6379
kv9s -host redis.example.com -port 6380 -db 1
kv9s -readonly                                # look, don't touch (good for production)
kv9s -v 3 -console                            # debug logging to stderr
kv9s -version
```

No Redis handy? Start a throwaway Valkey with `docker run --rm -p 6379:6379 valkey/valkey`.

## Command-line options

```
Connection:
  -host string      Redis/Valkey host (default from config, else "localhost")
  -port int         Port (default from config, else 6379)
  -password string  Password
  -db int           Database number (default from config, else 0)

Application:
  -readonly         Start in read-only mode (see below)
  -v int            Log verbosity 0-4: ERROR, WARN, INFO, DEBUG, TRACE (default 0)
  -console          Also write logs to stderr
  -version          Show version information
  -help             Show help
```

Flags override values from the config file.

## Configuration

The config file is `~/.kv9s/config.json`. If the file does not exist, the defaults below are used. [`config.example.json`](config.example.json) is a ready-to-copy starting point.

```json
{
  "redis": {
    "host": "localhost",
    "port": 6379,
    "password": "",
    "db": 0,
    "timeout": 5000,
    "pool_size": 10,
    "tls": {
      "enabled": false,
      "cert_file": "",
      "key_file": "",
      "ca_file": "",
      "insecure_skip_verify": false
    }
  },
  "ui": {
    "theme": "default",
    "refresh_interval": 1000,
    "max_keys": 1000,
    "show_memory": true,
    "show_ttl": true
  },
  "read_only": false
}
```

> **Credentials:** avoid committing a config file that contains a password. The `-password` flag can show up in shell history and process listings, so prefer a config file with `chmod 600`.

## Read-write and read-only mode

The header shows the current mode: a green **READ-WRITE** or a yellow **READ-ONLY** badge.

| | Read-write (default) | Read-only |
|---|---|---|
| Browse keys, Info, Monitor | yes | yes |
| Edit, delete, set TTL in the Keys view | yes | blocked |
| CLI view | any command | only known read commands (`GET`, `HGETALL`, `SCAN`, `INFO`, `CONFIG GET`, ...) |

- Start read-only with `-readonly` or `"read_only": true` in the config file.
- Press `m` at any time to switch. Going to read-only is immediate. Going to read-write asks for confirmation.
- Read-only is enforced in the client, so it covers the Keys view and the CLI view. Unknown commands are blocked, not allowed.
- This is a guard against slips, not a security boundary. Use a Redis ACL user with read-only permissions if you need a hard guarantee.
- Editing a string keeps its TTL. Setting a TTL of `0` removes the expiry.

### TLS

```json
{
  "redis": {
    "host": "secure-redis.example.com",
    "port": 6380,
    "tls": {
      "enabled": true,
      "cert_file": "/path/to/client.crt",
      "key_file": "/path/to/client.key",
      "ca_file": "/path/to/ca.crt",
      "insecure_skip_verify": false
    }
  }
}
```

`cert_file`, `key_file` and `ca_file` are optional. Use `insecure_skip_verify` only for testing.

## Keyboard shortcuts

### Global
| Key | Action |
|-----|--------|
| `1`-`6` | Switch view (Keys, Info, Monitor, CLI, Config, Help) |
| `ESC` | Back to Keys view |
| `m` | Toggle read-only / read-write mode |
| `?` | Help modal |
| `Ctrl+R` | Refresh current view |
| `Ctrl+C` | Quit |

Number keys and `m` work only when no input box has focus.

### Keys view
| Key | Action |
|-----|--------|
| `↑/↓` | Move through keys (details update as you move) |
| `Enter` | View key details |
| `/` | Focus the filter box (filters as you type) |
| `Tab` | Cycle focus |
| `r` | Reload keys |
| `e` | Edit the selected string value (read-write mode) |
| `d` | Delete the selected key, with confirmation (read-write mode) |
| `t` | Set or remove the TTL (read-write mode) |
| `Ctrl+L` | Clear filter (in the filter box) |
| `Ctrl+C` | Clear filter and return to the table (in the filter box) |
| `ESC` | Return to the table |

### Info view
| Key | Action |
|-----|--------|
| `r` | Refresh |

### Monitor view
| Key | Action |
|-----|--------|
| `s` | Start/stop live monitoring |
| `d` | Cycle refresh rate |
| `c` | Clear screen |
| `r` | Refresh metrics |
| `↑/↓` | Scroll |

### CLI view
| Key | Action |
|-----|--------|
| `Enter` | Execute command |
| `↑/↓` | Command history (input focused) or scroll (output focused) |
| `Tab` | Switch focus between input and output |
| `Ctrl+L` | Clear output |
| `PgUp/PgDn`, `Home/End` | Scroll output (output focused) |

> In read-write mode the CLI view sends whatever you type to the server, including destructive commands like `FLUSHALL`. Use `-readonly` when connected to production.

### Config view
| Key | Action |
|-----|--------|
| `s` | Save configuration to `~/.kv9s/config.json` |
| `r` | Reset to defaults |

## Current limitations

- Editing supports string values only. For hashes, lists, sets and sorted sets use the CLI view.
- Pub/Sub is not browsable yet. The Info view only shows the channel and pattern counts.
- Key listing is capped at 1,000 keys.
- `SCAN` runs against the connected node only, so cluster mode doesn't list keys from every node.
- Stream and other non-basic types are not displayed.
- The `theme`, `refresh_interval`, `max_keys`, `show_memory` and `show_ttl` settings are shown in the Config view but don't change behavior yet.

## Development

Requires Go 1.21 or later.

```bash
make build     # build ./kv9s with version info
make run       # go run .
make test      # run tests
make fmt       # go fmt ./...
```

Some tests need a Redis/Valkey server. They use `localhost:6379` (database 15 for the client tests), or the address in `REDIS_TEST_ADDR`, and skip when none is reachable.

More detail is in [docs/USAGE.md](docs/USAGE.md) and [docs/RELEASE_NOTES.md](docs/RELEASE_NOTES.md).

### Contributing
1. Fork the repository and create a feature branch.
2. Make your change and add tests where you can.
3. Run `make fmt test`.
4. Open a pull request describing the change.

## License

MIT. See [LICENSE](LICENSE).
