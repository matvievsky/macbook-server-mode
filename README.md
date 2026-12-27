# macbook-server-mode

A small Go CLI for macOS that keeps the Mac awake in "server mode" and
restores normal sleep behaviour when turned off.

## Why

`pmset -a disablesleep 1` alone does not stop the machine on newer
macOS versions: Maintenance Sleep / Sleep Service can still put it to
sleep, and the `SleepDisabled` flag can reset to 0 after wake. This tool
applies a complete profile and, optionally, runs a guard daemon that
re-applies it every minute.

## Usage

```sh
servermode on [hours]   # enable server mode; default 8 hours, 0 = unlimited
servermode off          # disable server mode
servermode status       # show pmset settings and saved state
servermode guard        # run the foreground guard daemon
servermode install      # install sudoers entry + LaunchAgent guard
servermode uninstall    # remove LaunchAgent guard + sudoers entry
servermode help
servermode version
```

`on`/`off` write `~/.config/macbook-server-mode/state.json` and apply
the profile immediately with `sudo -n pmset -a <key> <value>`, verifying
each call and exiting non-zero if any call fails. A best-effort desktop
notification is shown on `on`/`off`.

## Profiles

On:

| Setting      | Value |
| ------------ | ----- |
| disablesleep | 1     |
| autorestart  | 1     |
| powernap     | 0     |
| tcpkeepalive | 0     |

Off:

| Setting      | Value |
| ------------ | ----- |
| disablesleep | 0     |
| powernap     | 1     |
| tcpkeepalive | 1     |

`autorestart` is left untouched when turning off.

## Guard

The guard (`servermode guard`) reads the state file every 60 seconds
and re-enforces the desired profile. If a timed `on` has passed its
deadline, the guard switches the state to `off` and applies the off
profile. This compensates for settings resetting after wake.

## Install

`servermode install`:

1. Writes `/etc/sudoers.d/macbook-server-mode` with NOPASSWD rules for
   the four managed `pmset` keys, validated with `visudo -cf` first.
2. Writes `~/Library/LaunchAgents/com.matvievsky.macbook-server-mode-guard.plist`
   running `<binary path> guard` with `RunAtLoad` and `KeepAlive`.
3. Bootstraps the agent with `launchctl bootstrap gui/<uid>`.

`servermode uninstall` boots out the agent and removes both files.

## Build

```sh
go build -o bin/servermode ./cmd/servermode
go test ./...
```
