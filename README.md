# syspressure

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

## License

MIT — see [LICENSE](LICENSE).
