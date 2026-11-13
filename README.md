# claudeorch

**A command-line account switcher for [Claude Code](https://claude.ai/code).** Save multiple Anthropic logins, swap between them in one command, or run them in parallel terminals — without re-authenticating through the browser.

[![GitHub release](https://img.shields.io/github/v/release/DhilipBinny/claudeorch?display_name=tag&sort=semver&color=00ADD8)](https://github.com/DhilipBinny/claudeorch/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/DhilipBinny/claudeorch)](https://goreportcard.com/report/github.com/DhilipBinny/claudeorch)
[![Platforms](https://img.shields.io/badge/platforms-Linux%20%7C%20macOS-lightgrey)]()

```bash
curl -fsSL https://raw.githubusercontent.com/DhilipBinny/claudeorch/main/install.sh | sh
```

---

## What it does

Claude Code authenticates one Anthropic account at a time. With two Max subscriptions or multiple orgs, you end up cycling through `claude /logout` → browser OAuth → `claude /login` every time you switch.

`claudeorch` saves named profiles and gives you:

- 🔁 **Instant switching** — `claudeorch swap work`, no browser.
- 🪟 **Parallel sessions** — `claudeorch launch home` in a separate terminal runs alongside without conflict. Launch the same profile as many times as you like, from any folder.
- 🔑 **OAuth and API-key profiles** — save a Claude Code login or an Anthropic API key under a name, and switch between them the same way.
- 🖥️ **tmux workflow** — run, watch and browse many Claude sessions across profiles with `mux`, `dash`, `watch` and `sessions`.
- 📊 **Live usage** — 5H + 7D quota bars per account, straight from Anthropic's usage API.
- 🔒 **Safe by default** — atomic writes, session-aware gates, strict permissions, zero telemetry.

```text
$ claudeorch status
Active profile: work (alice@example.com)
  5H  ███░░░░░░░░░░░░  29%  resets 12m
  7D  █░░░░░░░░░░░░░░   9%  resets 6d4h

Sessions: 1 running
  terminal  pid=12345  profile=work  cwd=/home/alice/project

1 other profile. Run 'claudeorch list' for all usage.
```

---

## Install

**One-liner (Linux + macOS):**

```bash
curl -fsSL https://raw.githubusercontent.com/DhilipBinny/claudeorch/main/install.sh | sh
```

Detects your OS + CPU, downloads the matching binary from the latest [release](https://github.com/DhilipBinny/claudeorch/releases/latest), SHA-256 verifies it, and installs to `~/.local/bin/claudeorch`.

Once installed, update with `claudeorch upgrade`.

> If you run a build from a fork or branch, don't use `claudeorch upgrade` — it replaces your binary with the latest upstream release.

Alternatives: `go install github.com/DhilipBinny/claudeorch/cmd/claudeorch@latest`, or clone + `go build`.

---

## Quick start

```bash
# You're logged into Claude Code as account A (e.g. work).
# Save it FIRST — before logging out, or the tokens vanish.
claudeorch add work

# Now switch safely.
claude /logout
claude /login                     # as account B (home)
claudeorch add home

# From here on, switching is one command:
claudeorch swap home              # live ~/.claude/ now = home
claudeorch swap work              # back to work

# Or run both in parallel, one per terminal:
claudeorch launch work    # terminal A
claudeorch launch home    # terminal B

# Start a profile in a specific folder, or pass flags to claude after --:
claudeorch launch --cwd ~/code/app work
claudeorch launch work -- --dangerously-skip-permissions
```

claudeorch's own flags (`--force`, `--cwd`, `--isolated`) go **before** the profile name; everything after it is handed to `claude`.

### API-key profiles

If Claude Code is logged in with an Anthropic API key (or `ANTHROPIC_API_KEY` is set and approved), `claudeorch add <name>` saves it like any other profile. API-key profiles work with `swap`, `launch`, `doctor` and `refresh`. They have no quota bars (usage is only available for OAuth logins) and are exempt from the token-expiry and double-holder checks, since keys don't rotate.

### Tmux sessions

```bash
claudeorch mux start mywork --profile work --cwd ~/code/app   # Claude in a tmux session
claudeorch mux list                                           # sessions and windows
claudeorch mux send mywork:1 "fix the tests"                  # type into a session
claudeorch mux peek mywork                                    # read its output
claudeorch dash                                               # live TUI over all sessions
claudeorch watch start                                        # notify when Claude needs you
claudeorch sessions                                           # browse past conversations
```

`mux` window numbers follow your tmux `base-index`.

> **Golden rule:** always `claudeorch add` *before* `claude /logout`. Logging out deletes the local tokens.

---

## Commands

| Area | Commands |
| --- | --- |
| Profiles | `add`, `list`, `status`, `swap`, `launch`, `refresh`, `rename`, `remove`, `sync` |
| Sessions | `mux`, `dash`, `watch`, `sessions`, `session` |
| Health & setup | `doctor`, `statusline`, `completion` |
| Maintenance | `upgrade`, `purge`, `uninstall` |

Run `claudeorch <command> --help` for flags, or see the full [commands reference](docs/COMMANDS.md).

---

## FAQ

**Will this get my account banned?** No. `claudeorch` only reads and writes the same files Claude Code writes, using Anthropic's own OAuth refresh endpoint. It's not a proxy, not a wrapper, not a scraper.

**Does it support Windows?** Not yet. Linux and macOS today; Windows is planned. Use WSL2 in the meantime. The tmux commands need `tmux`.

**Does it work with Claude API keys?** Yes. A Claude Code login made with an API key is saved as an API-key profile and can be swapped or launched like any other. API-key profiles show no usage bars.

**Where are credentials stored?** On macOS, in the Keychain where Claude Code keeps them. On Linux, in the Secret Service keyring (via `secret-tool`) when one is available, otherwise in `~/.claude/.credentials.json`. Set `CLAUDEORCH_NO_KEYCHAIN=1` to force the file.

---

## Documentation

- **[Commands reference](docs/COMMANDS.md)** — every subcommand, flag, and exit code
- **[Architecture](docs/ARCHITECTURE.md)** — how the atomic swap, isolation, and OAuth refresh actually work
- **[Security](SECURITY.md)** — threat model, crypto choices, vulnerability reporting

---

## Contributing

- 🐛 [Report a bug](https://github.com/DhilipBinny/claudeorch/issues)
- 💬 [Start a discussion](https://github.com/DhilipBinny/claudeorch/discussions)
- ⭐ Star the repo to follow progress

---

## Disclaimer

`claudeorch` is a third-party tool. It is **not affiliated with, endorsed by, or sponsored by Anthropic**. It interoperates with Claude Code's on-disk file formats and OAuth endpoints and may break if Anthropic changes either — fixes land quickly when that happens.

## License

[MIT](LICENSE) © 2026 Dhilip Binny
