# sgdu - Simple Go Disk Usage

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/github/go-mod/go-version/diaz3618/sgdu)](https://github.com/diaz3618/sgdu)

A simple disk usage analyzer written in Go. Shows disk capacity and usage for all mounted drives and partitions with not so boring output.

## Why?

Sometimes you just want to quickly see how much space is left on your disks without all the bells and whistles. That's what sgdu does, it gives you a clean, ok looking overview of your disk usage.

## Installation

### Quick Install (Recommended)

```bash
git clone https://github.com/diaz3618/sgdu.git
cd sgdu
./install.sh
```

The install script will:
- Detect your Linux distribution
- Install Go if not already installed
- Download dependencies and build the binary
- Create a symlink in `/usr/local/bin` for global access

### Manual Install

Build from source:

```bash
git clone https://github.com/diaz3618/sgdu.git
cd sgdu
go build -o sgdu cmd/sgdu/*.go
```

Or using make:

```bash
make build
sudo make install  # installs to /usr/local/bin
```

### Uninstall

```bash
./uninstall.sh
```

## Usage

```bash
sgdu                    # Show all mounted disks
sgdu -u                 # Sort by usage percentage
sgdu -a                 # Show all filesystems (including pseudo filesystems)
sgdu -p /home           # Show usage for specific path
sgdu -d /var/log        # Analyze directory and show largest files/folders
sgdu -d /var/log -t 10  # Show top 10 largest items
sgdu -P -d .            # Use parallel scanning for faster analysis
sgdu -D 3 -d /home      # Limit directory scanning to 3 levels deep
sgdu -h                 # Show help
sgdu -v                 # Show version
```

## Options

- `-all, -a` - Show all filesystems (including pseudo filesystems like proc, sysfs, tmpfs)
- `-usage, -u` - Sort by usage percentage (highest first)
- `-path, -p <path>` - Show disk usage for a specific path
- `-dir, -d <path>` - Analyze directory and show largest files/folders
- `-top, -t <n>` - Show top N largest items (default: 20, use with -dir)
- `-parallel, -P` - Use parallel scanning for faster analysis
- `-depth, -D <n>` - Maximum depth for directory scanning (0 = unlimited)
- `-version, -v` - Show version information
- `-help, -h` - Show this help message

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
$ sgdu -p /

╔═════════════════════════╗
║  Disk Usage for: /      ║
╚═════════════════════════╝

╭───────────────────── Disk Statistics ──────────────────────╮
│ ● Total:     239.00 GB                                     │
│ ● Used:      125.07 GB                                     │
│ ● Available: 111.98 GB                                     │
│                                                            │
│ ● Usage:     52.3%                                         │
╰────────────────────────────────────────────────────────────╯
```

Analyze directory:
```bash
$ sgdu -d /var/log -t 5

╔═════════════════════════════════╗
║  Directory Analysis: /var/log   ║
╚═════════════════════════════════╝

╭───────────────────────── Summary ──────────────────────────╮
│ ● Total Size:    150.24 MB                                 │
│ ● Files:         1,234                                     │
│ ● Directories:   56                                        │
│ ● Scan Time:     25ms                                      │
╰────────────────────────────────────────────────────────────╯

Top Directories:

 1. /var/log/journal                                      89.45 MB ( 59.5%)
 2. /var/log/httpd                                        32.11 MB ( 21.4%)
 3. /var/log/audit                                        15.67 MB ( 10.4%)
 4. /var/log/sa                                            8.23 MB (  5.5%)
 5. /var/log/cups                                          2.89 MB (  1.9%)


Top Files:

 1. /var/log/messages                                     45.32 MB ( 30.2%)
 2. /var/log/journal/system.journal                       38.90 MB ( 25.9%)
 3. /var/log/audit/audit.log                              12.45 MB (  8.3%)
 4. /var/log/httpd/access_log                             11.23 MB (  7.5%)
 5. /var/log/dnf.log                                       8.76 MB (  5.8%)
```

## Features

- Clean, professional output with Unicode box drawing
- Visual progress bars and pie charts for disk usage
- Directory analysis with largest files and folders
- Parallel scanning for faster directory analysis
- Configurable depth limiting for directory traversal
- Sort by usage percentage or mount point
- System overview with total capacity and usage
- Color-coded usage warnings (green → cyan → yellow → red)
- Filter pseudo filesystems or show all with `-all` flag
- Short and long flag aliases for convenience

## How it works

sgdu reads `/proc/mounts` to find mounted filesystems and uses `statfs(2)` system call (via `golang.org/x/sys/unix`) to get disk usage statistics. It filters out pseudo filesystems like proc, sysfs, tmpfs, etc.

## Requirements

- Go 1.21 or later
- Linux (uses `/proc/mounts` and Unix system calls)

## Acknowledgement

https://github.com/dundee/gdu

- There I was using "du" and I though "why not make a better looking version of this?". Then I noticed someone already did (never fails).

## License

MIT
