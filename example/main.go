// Command example prints a single system-resource snapshot and pressure
// classification for the current directory's disk, then exits. Run it with:
//
//	go run ./example
package main

import (
	"fmt"

	"github.com/hairglasses-studio/syspressure"
)

func main() {
	status := syspressure.Check(".")
	fmt.Printf("disk: %.1f%% used, mem_alloc=%.1fMB, goroutines=%d, healthy=%v\n",
		status.DiskUsedPct, status.MemAllocMB, status.NumGoroutine, status.IsHealthy())

	report := syspressure.SnapshotPressure(".")
	fmt.Println(report.Summary())
}
