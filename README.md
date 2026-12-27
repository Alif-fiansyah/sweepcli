# SWEEP

A fast, minimal, cross-platform terminal system cleaner and optimizer written in Go. Built with a clean TUI dashboard inspired by modern CLI tools, with a safe **Dry-Run (`SAFE`)** mode enabled by default so nothing gets deleted by accident.

<img width="1643" height="979" alt="image" src="https://github.com/user-attachments/assets/24d579ac-d0a6-4133-85fd-12831452122e" />

## Supported Platforms

* **Linux** (`yay`, `pacman`, `apt`, `systemd journal`)
* **macOS** (`brew`, `~/Library/Caches`, `~/Library/Logs`, `~/.Trash`)
* **Windows** (`choco`, `winget`, `%TEMP%`, `%LOCALAPPDATA%`)

## Features

1. **Quick Clean** — Clear user temp files, thumbnails, and Trash across Linux, macOS, and Windows.
2. **Package Cleaner** — Interactive cleanup for orphan packages and cache (`yay`, `pacman`, `apt`, `brew`, `choco`). Prompts for confirmation (`Y/n`) before removing anything.
3. **Large File Finder** — Scan your home directory and list the top 10 largest files (`>= 50 MB`).
4. **RAM & Processes** — View the top 10 RAM-consuming processes and terminate them by PID.
5. **Log & Journal Cleanup** — Vacuum `systemd` journal logs to `100 MB` (Linux), clean `~/Library/Logs` (macOS), or clear `Windows\Temp` (Windows).
6. **Disk Usage** — Analyze and rank top-level folders in your home directory (`> 10 MB`).
7. **App & Dev Cache** — Selectively clean caches for Brave, Chrome, Firefox, Spotify, Go (`go-build`), npm, pip, VS Code, and Discord.
8. **SAFE / LIVE Mode Toggle** — Switch between Dry-Run preview (`SAFE`) and actual deletion (`LIVE`).

## Requirements

* [Go](https://go.dev/) `1.21+` (only required if building from source)
* **Font:** Any [Nerd Font](https://www.nerdfonts.com/) (e.g., `IosevkaNerdFont`, `JetBrainsMono Nerd Font`, `Hack Nerd Font`) is recommended so menu icons render properly.

## Installation & Usage

### Pre-built Binaries

Download the binary for your OS from the [Releases](https://github.com/Alif-fiansyah/sweepcli/releases) page:

* **Linux:** `sweep-linux`
* **Windows:** `sweep-windows.exe`
* **macOS (Apple Silicon):** `sweep-macos-arm64`

On Linux/macOS, make it executable and run:

```bash
chmod +x sweep-linux
./sweep-linux
```

### Build from Source

```bash
git clone [https://github.com/Alif-fiansyah/sweepcli.git](https://github.com/Alif-fiansyah/sweepcli.git)
cd sweepcli
go run ./cmd/main.go
```

Or compile a binary to run from anywhere:

```bash
go build -o sweep ./cmd/main.go
sudo mv sweep /usr/local/bin/
sweep
```

### Cross-Compile for All Platforms

```bash
GOOS=linux GOARCH=amd64 go build -o build/sweep-linux ./cmd/main.go
GOOS=windows GOARCH=amd64 go build -o build/sweep-windows.exe ./cmd/main.go
GOOS=darwin GOARCH=arm64 go build -o build/sweep-macos-arm64 ./cmd/main.go
```

## Safety Notice

* **Dry-Run (`SAFE`) mode is ON by default.** You must explicitly switch to `LIVE` mode (menu `8`) before any files are deleted or processes are terminated.
* **Package Cleaner** runs interactively without `--noconfirm` so you can review packages and decline removal of important dependencies (e.g., `go`, `rust`).

## Tech Stack

* [Go](https://go.dev/)
* [Lip Gloss](https://github.com/charmbracelet/lipgloss) — terminal styling & layout
* [gopsutil](https://github.com/shirou/gopsutil) — cross-platform RAM, disk, and process info

## License

MIT © [Alif-fiansyah](https://github.com/Alif-fiansyah)
