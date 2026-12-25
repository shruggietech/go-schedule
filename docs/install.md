---
title: Installation
nav_order: 2
has_children: true
---

# Installing go-schedule

go-schedule ships per-platform. Pick the guide for your operating system:

- **[Windows](INSTALL-windows.md)**, the `.msi`, the Windows service, `PATH`, upgrading, and uninstalling.
- **[Linux](INSTALL-linux.md)**, the release archive, systemd registration, and data paths.
- **[macOS](INSTALL-macos.md)**, the desktop bundle versus headless, launchd, and the boot-persistence caveat that catches people out.

After installation, follow [Your first useful task](first-task.md) for a supplied file-snapshot example with output inspection and failure recovery. Each platform guide is self-contained. Once installed, the [`gosched` command reference](cli.md) covers every command and flag.

The Wails control center is the maintained desktop application and uses the `gosched-gui` launch name. Published v2.0.3 is available from the [latest-release page](https://github.com/shruggietech/go-schedule/releases/latest). This release adopts a current-only prelaunch state policy: fresh stores initialize directly, valid current stores reopen, and historical formats require an explicit developer-controlled reset. Desktop preferences start from current defaults when absent and do not import Fyne state. See [Current state and explicit reset](#current-state-and-explicit-reset).

## Current state and explicit reset

**v2.1.0 requires schema 26.** The daemon initializes a fresh store or reopens valid schema 26 data with the same identity. It refuses obsolete stores, including v2.0.3 schema 24 and development schema 25, without conversion or automatic deletion. Preserve the original data before changing versions. An in-place binary update does not migrate the database. Metrics helpers use format 4 and likewise refuse older layouts.

For disposable development state, stop every process using the affected path. Either select a new empty data/database path or explicitly remove the obsolete development database together with its SQLite sidecar files after confirming the exact path and any desired backup. A new application store creates a new daemon identity. Do not delete an active database or treat another application's database as disposable. There is no automatic reset command for application or helper databases. Current user preferences have the separate explicit reset command `gosched preferences reset --scope all`; it does not alter daemon data.
