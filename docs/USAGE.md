# kv9s Usage Guide

## Quick start

```bash
make build                 # or: go build -o kv9s .
./kv9s         # connects to localhost:6379
./kv9s -host redis.example.com -port 6380 -password mypassword
```

## Command-line options

| Flag | Description |
|------|-------------|
| `-host string` | Redis/Valkey host (default `localhost`) |
| `-port int` | Port (default `6379`) |
| `-password string` | Password |
| `-db int` | Database number (default `0`) |
| `-readonly` | Start in read-only mode |
| `-v int` | Log verbosity 0-4: ERROR, WARN, INFO, DEBUG, TRACE (default `0`) |
| `-console` | Also write logs to stderr |
| `-version` | Show version information |
| `-help` | Show help |

Flags override the config file.

Logs go to `~/.kv9s/logs/app.log`. If something looks wrong, run with `-v 3` or `-v 4`.

## Configuration file

The app reads `~/.kv9s/config.json`. If the file is missing, defaults are used. You can copy [`config.example.json`](../config.example.json) as a starting point, or press `s` in the Config view to save the active settings.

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

Notes:
- Keep the file private (`chmod 600`) if it contains a password.
- The `ui` settings are displayed in the Config view but don't change behavior yet.

## Views

Switch views with the number keys (when no input box has focus).

### 1. Keys
- Lists keys with type, TTL and memory use. Keys are loaded with `SCAN`, capped at 1,000 keys.
- `/` focuses the filter box. The list filters as you type.
- `Enter` (or moving the selection) shows the value and details of the selected key.
- `Tab` cycles focus between the table, filter and details.
- `r` reloads keys. `Ctrl+L` clears the filter, `ESC` returns to the table.
- Value display supports string, list, set, hash and zset. Other types, such as streams, show as unsupported.
- `e` edits the selected string value in a dialog (the TTL is kept). Other types: use the CLI view.
- `d` deletes the selected key after a confirmation (Cancel is the default button).
- `t` sets the TTL in seconds. `0` removes the expiry.
- The edit, delete and TTL actions need read-write mode (see below).

### 2. Info
Server information and statistics. `r` refreshes.

### 3. Monitor
- `s` starts and stops live monitoring, `d` cycles the refresh rate, `c` clears the screen, `r` refreshes.
- Shows clients, memory, ops/sec, hit/miss rates, command stats, slow log, and cluster nodes if the server is in cluster mode.

### 4. CLI
- Type a command and press `Enter`, for example `PING`, `GET mykey`, `TTL mykey`, or `EXPIRE mykey 60`.
- `↑/↓` browses history when the input is focused. `Tab` moves focus to the output so you can scroll with `↑/↓`, `PgUp/PgDn` and `Home/End`.
- `Ctrl+L` clears the output.
- In read-write mode commands are sent as typed, including destructive ones like `DEL` and `FLUSHALL`. In read-only mode only known read commands run.

### 5. Config
Shows the active configuration. `s` saves it to the config file, `r` resets to defaults.

### 6. Help
Keyboard shortcut reference. `?` opens the same help as a modal from any view.

## Read-write and read-only mode

The header badge shows the mode: green **READ-WRITE** or yellow **READ-ONLY**.

- Start in read-only with `-readonly` or `"read_only": true`.
- Press `m` to switch. Read-only takes effect immediately. Read-write asks for confirmation.
- Read-only blocks `e`, `d` and `t` in the Keys view and every CLI command that is not on the built-in list of read commands (`GET`, `HGETALL`, `SCAN`, `INFO`, `CONFIG GET`, `SLOWLOG GET` and similar). `CONFIG SET`, `CLIENT KILL`, `FLUSHALL`, `EVAL` and anything unknown are blocked.
- It is a safety guard, not a security boundary. For a hard guarantee, connect with a Redis ACL user that has read-only permissions.

## Pub/Sub

There is no Pub/Sub browser yet. The Info view shows `pubsub_channels` and `pubsub_patterns` (the counts). You can run `PUBSUB CHANNELS`, `PUBSUB NUMSUB` and `PUBSUB NUMPAT` in the CLI view. `SUBSCRIBE` and `MONITOR` are not supported there.

## Keyboard shortcuts

### Global
| Key | Action |
|-----|--------|
| `1`-`6` | Switch view |
| `ESC` | Back to Keys view |
| `m` | Toggle read-only / read-write |
| `?` | Help modal |
| `Ctrl+R` | Refresh current view |
| `Ctrl+C` | Quit |

### Keys view
| Key | Action |
|-----|--------|
| `↑/↓` | Navigate keys |
| `Enter` | View key details |
| `/` | Focus filter |
| `Tab` | Cycle focus |
| `r` | Reload keys |
| `e` | Edit string value (read-write) |
| `d` | Delete key (read-write) |
| `t` | Set/remove TTL (read-write) |
| `Ctrl+L` | Clear filter (in filter box) |
| `Ctrl+C` | Clear filter and return to table (in filter box) |

### Monitor view
| Key | Action |
|-----|--------|
| `s` | Start/stop monitoring |
| `d` | Cycle refresh rate |
| `c` | Clear screen |
| `r` | Refresh |

### CLI view
| Key | Action |
|-----|--------|
| `Enter` | Execute command |
| `↑/↓` | History / scroll |
| `Tab` | Switch input/output focus |
| `Ctrl+L` | Clear output |

## Examples

```bash
# Local server
./kv9s

# Remote server with auth and a specific database
./kv9s -host redis.example.com -port 6380 -password secret -db 2

# Use the config file but override the database
./kv9s -db 3

# Look but don't touch
./kv9s -readonly

# Debug logging in the terminal
./kv9s -v 4 -console
```

## Troubleshooting

**Cannot connect**
- Check that the server is running and that host and port are correct.
- Check the password and, for TLS servers, the `tls` section of the config.
- Run with `-v 3 -console` and look at the connection error.

**Missing keys**
- Only the first 1,000 keys are shown. Use `/` to narrow the list.
- In cluster mode, only the connected node is scanned.

**Build problems**
- Go 1.21 or later is required.
- Run `go mod tidy` to resolve dependencies.
