# hype-moms

A terminal UI for managing Hyprland monitor configurations. Toggle monitors on/off, see connection status, and reload your setup — all without editing config files by hand.

## Requirements

- [Hyprland](https://hyprland.org/) with `hyprctl` available in your PATH
- Go 1.26+

## Install

```sh
Build from source:

```sh
git clone https://github.com/JohnnyBaptista/hype-moms
cd hype-moms
go build -o hype-moms .
```

## Usage

```sh
hype-moms
```

By default it reads your monitor config from `~/.config/hypr/monitors.conf` and stores its own config at `~/.config/hype-moms/config.json`.

To use a custom config path:

```sh
hype-moms -config /path/to/config.json
```

### Config

The tool config (`config.json`) has one field:

| Field           | Default                              | Description                        |
|-----------------|--------------------------------------|------------------------------------|
| `monitors_conf` | `~/.config/hypr/monitors.conf`       | Path to your Hyprland monitors config |

### Keybindings

| Key                      | Action                       |
|--------------------------|------------------------------|
| `Up` / `k`               | Move cursor up               |
| `Down` / `j`             | Move cursor down             |
| `Enter` / `Space`        | Toggle selected monitor      |
| `r`                      | Reload config from disk      |
| `q` / `Esc` / `Ctrl+C`   | Quit                         |

## License

MIT
