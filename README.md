# sgdu - Simple Go Disk Usage

[![Go Report Card](https://goreportcard.com/badge/github.com/diaz3618/sgdu)](https://goreportcard.com/report/github.com/diaz3618/sgdu)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/github/go-mod/go-version/diaz3618/sgdu)](https://github.com/diaz3618/sgdu)

A simple disk usage analyzer written in Go. Shows disk capacity and usage for all mounted drives and partitions with not so boring output.

## Why?

Sometimes you just want to quickly see how much space is left on your disks without all the bells and whistles. That's what sgdu does - it gives you a clean, ok looking overview of your disk usage.

## Installation

Build from source:

```bash
git clone https://github.com/diaz3618/sgdu.git
cd sgdu
go build -o sgdu ./cmd/sgdu
```

Or using make:

```bash
make build
sudo make install  # installs to /usr/local/bin
```

## Usage

```bash
sgdu                  # show all mounted disks
sgdu -usage           # sort by usage percentage
sgdu -path /home      # show usage for specific path
sgdu -help            # show help
sgdu -version         # show version
```

## Examples

Show all disks:
```bash
$ sgdu

╔═══════════════════════════════╗
║  Disk Usage Summary           ║
╚═══════════════════════════════╝

╭───────────────────── System Overview ──────────────────────╮
│ ● Mounted Filesystems: 3                                   │
│ ● Total Capacity:      478.94 GB                           │
│ ● Total Used:          250.50 GB                           │
╰────────────────────────────────────────────────────────────╯

MOUNT POINT                    FILESYSTEM      SIZE         USED         AVAILABLE    USE%
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
/                     btrfs   239.00 GB    125.07 GB    111.98 GB  52.3%  [██████████          ]
/boot                 ext4    973.42 MB    366.96 MB    539.26 MB  37.7%  [███████             ]
/home                 btrfs   239.00 GB    125.07 GB    111.98 GB  52.3%  [██████████          ]
```

Check specific path:
```bash
$ sgdu -path /

╔═══════════════════════════════╗
║  Disk Usage for: /            ║
╚═══════════════════════════════╝

╭───────────────────── Disk Statistics ──────────────────────╮
│ ● Total:     239.00 GB                                     │
│ ● Used:      125.07 GB                                     │
│ ● Available: 111.98 GB                                     │
│                                                            │
│ ● Usage:     52.3%                                         │
╰────────────────────────────────────────────────────────────╯
```

## Features

- Nice looking output, easy-to-read
- Visual progress bars for disk usage
- Sort by usage percentage or mount point
- System overview with total capacity and usage
- Color-coded usage warnings (green, yellow, orange, red)

## How it works

sgdu reads `/proc/mounts` to find mounted filesystems and uses `statfs(2)` system call (via `golang.org/x/sys/unix`) to get disk usage statistics. It filters out pseudo filesystems like proc, sysfs, tmpfs, etc.

## Requirements

- Go 1.21 or later
- Linux (uses `/proc/mounts` and Unix system calls)

## License

MIT
