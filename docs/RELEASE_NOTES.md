# kv9s Release Notes

Releases are published on the [GitHub releases page](https://github.com/mohan-s-gopal/kv9s/releases), where GoReleaser generates the changelog for each tag.

## Unreleased

### Renamed to kv9s
- The project, module path (`github.com/mohan-s-gopal/kv9s`), binary, Docker image, release archives (`kv9s_<OS>_<arch>`) and config directory (`~/.kv9s/`) now use the name `kv9s`.
- An existing `~/.redis-valkey-tui/config.json` is still read if `~/.kv9s/config.json` doesn't exist. Logs now go to `~/.kv9s/logs/app.log`.

### New
- **Read-write and read-only modes.** Start with `-readonly` or `"read_only": true`, or press `m` to switch. The header shows the mode. Read-only blocks edits, deletes, TTL changes and any CLI command that is not a known read command.
- **Edit, delete and TTL actions in the Keys view** (`e`, `d`, `t`). Editing a string keeps its TTL. Deleting asks for confirmation.

### Fixes
- Documentation, in-app help and `-help` output now match the real keybindings and features.
- Removed references to the old project name (`redis-cli-dashboard`) and to modes that do not exist (Analytics, Connections, F-keys).
- GoReleaser now injects version, commit and build time into the right package, so `-version` reports real values in release binaries.
- `config.example.json` now has TLS disabled, so copying it as-is works against a plain local server.
- The Keys list repaints after a background reload, keeps the selected key and re-applies the active filter.
- `Client.TTL` now returns `-1` for keys with no expiry (it returned `0`).
- The header no longer says "redis-dashboard".
- The logger no longer panics when the log file can't be created.
- Removed the committed `config.json` and a stale build artifact from version control. `/config.json` is now git-ignored.

## Current feature set

- **Keys view:** filterable key list using `SCAN` (up to 1,000 keys), type, TTL and memory display, value viewer for string, list, set, hash and zset, plus edit (strings), delete and TTL actions.
- **Info view:** server info and statistics.
- **Monitor view:** live clients, memory, ops/sec, hit/miss rate, command stats, slow log and cluster nodes.
- **CLI view:** run commands with history and scrollable output.
- **Config view:** view, save, and reset configuration.
- TLS support, JSON config file and command-line overrides.

## Known limitations

- Editing supports string values only.
- Pub/Sub is not browsable. The Info view shows only channel and pattern counts.
- Cluster mode only scans the connected node.
- `ui.theme`, `ui.refresh_interval`, `ui.max_keys`, `ui.show_memory` and `ui.show_ttl` are not applied yet.
- No mouse support is enabled.

## Roadmap ideas

- Pub/Sub view (channels, subscriber counts, live message tail)
- Editing for hashes, lists, sets and sorted sets
- Multiple saved connections
- Streams and other data types in the value viewer
- Cluster-wide key scanning
- Homebrew tap
