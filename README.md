# syspressure

> **Maintenance has ended.** The source and documentation remain available for existing Go imports and reference. No further releases or fixes are planned.

[![ci](https://github.com/hairglasses-studio/syspressure/actions/workflows/ci.yml/badge.svg)](https://github.com/hairglasses-studio/syspressure/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/hairglasses-studio/syspressure.svg)](https://pkg.go.dev/github.com/hairglasses-studio/syspressure) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Cross-platform disk, memory, and goroutine status checks plus a
Low/Medium/High/Critical load and memory pressure classifier for
long-running agentic or batch workloads — the kind of thing you want
polling in the background of a multi-hour job so it can throttle itself
before the disk fills up or memory runs away.

The clean part is the cross-platform build-tag pattern: `pressure.go` holds
all the OS-independent classification logic and calls two small seams
(`readLoadAverageSysctl` and `readMemoryDarwin`) that are implemented once
per platform behind `//go:build linux` and `//go:build darwin` files. Linux
reads `/proc/loadavg` and `/proc/meminfo` directly; Darwin shells out to
`sysctl` and `vm_stat`. Callers never see the split — `readLoadAverage()`
and `readSystemMemory()` pick the right backend at compile time, so adding a
third platform means adding one more `_<os>.go` file, not touching the
classifier.

## What it gives you

- `Check(path)` — a point-in-time `Status`: disk free/total/used%, current
  process memory allocation, goroutine count, and any threshold warnings.
- `SnapshotPressure(diskPath)` — a single `PressureReport` combining CPU
  load, memory, and disk into one overall `PressureLevel`
  (`low`/`medium`/`high`/`critical`) with a recommended `ThrottleAction`
  (`none`/`reduce-workers`/`pause-launches`/`emergency-stop`).
- `NewPressureMonitor(interval, diskPath)` — a background poller you can
  `Start(ctx)` / `Stop()`, with `OnPressureChange` callbacks that fire only
  on level transitions (not every poll), so you can wire pressure directly
  into a worker-pool throttle without polling logic in your own code.
- `CheckProcessMemory(limitBytes)` — per-process RSS shedding: reads
  `/proc/self/status`, compares against a limit (or total system memory as
  a conservative fallback), and reports whether the process should shed
  load.

## Install

```sh
go get github.com/hairglasses-studio/syspressure
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/hairglasses-studio/syspressure"
)

func main() {
	status := syspressure.Check("/var/lib/myapp")
	if !status.IsHealthy() {
		fmt.Println("warnings:", status.Warnings)
	}

	report := syspressure.SnapshotPressure("/var/lib/myapp")
	fmt.Println(report.Summary())
	// pressure=medium cpu=medium(72%) mem=low(41%) disk=low(38%) action=reduce-workers

	switch report.Recommendation {
	case syspressure.ThrottleReduceWorkers:
		// shrink your worker pool
	case syspressure.ThrottlePauseLaunches:
		// stop starting new work, let in-flight work finish
	case syspressure.ThrottleEmergencyStop:
		// stop everything non-essential right now
	}
}
```

For continuous polling with change-only callbacks:

```go
pm := syspressure.NewPressureMonitor(5*time.Second, "/var/lib/myapp")
pm.OnPressureChange(func(r syspressure.PressureReport) {
	log.Println("pressure transitioned:", r.Summary())
})
go pm.Start(ctx)
defer pm.Stop()
```

See [`example/main.go`](example/main.go) for a runnable snapshot (`go run
./example`).

## Platform support

| OS      | Load average        | Memory                          |
|---------|----------------------|----------------------------------|
| Linux   | `/proc/loadavg`      | `/proc/meminfo`                 |
| Darwin  | `sysctl vm.loadavg`  | `sysctl hw.memsize` + `vm_stat`  |

Disk stats (`Check`) use `syscall.Statfs` and work on any Unix the Go
`syscall` package supports.

## Status

No tagged releases yet. The API may change before v1.0.

## Related

Part of a set of small Go packages for running fleets of coding agents:

- [mcp-gateway](https://github.com/hairglasses-studio/mcp-gateway): JSON-RPC reverse proxy for MCP servers
- [hook-runner](https://github.com/hairglasses-studio/hook-runner): governed hook execution for agent tool use
- [agent-patterns](https://github.com/hairglasses-studio/agent-patterns): multi-agent coordination primitives
- [durable-recovery](https://github.com/hairglasses-studio/durable-recovery): crash recovery and resume for agent sessions
- [leasequeue](https://github.com/hairglasses-studio/leasequeue): crash-safe work leases with fencing tokens
- [worktree-isolate](https://github.com/hairglasses-studio/worktree-isolate): git worktrees for parallel agents
- [agentloop](https://github.com/hairglasses-studio/agentloop): guarded control loop with budget enforcement
- [agent-consensus](https://github.com/hairglasses-studio/agent-consensus): quorum before an agent acts
- [provider-quota](https://github.com/hairglasses-studio/provider-quota): LLM rate-limit headroom signal
- [provider-shim](https://github.com/hairglasses-studio/provider-shim): one interface over the Claude, Codex and Gemini CLIs
- [browserctl](https://github.com/hairglasses-studio/browserctl): Chrome DevTools Protocol reliability facade

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report security issues as described in [SECURITY.md](SECURITY.md).

## License

MIT — see [LICENSE](LICENSE).
