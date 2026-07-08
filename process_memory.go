package syspressure

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const DefaultProcessRSSShedThresholdPct = 80.0

// ProcessMemoryReport describes current process RSS pressure.
type ProcessMemoryReport struct {
	RSSBytes     uint64  `json:"rss_bytes"`
	LimitBytes   uint64  `json:"limit_bytes"`
	UsedPct      float64 `json:"used_pct"`
	ThresholdPct float64 `json:"threshold_pct"`
	ShedLoad     bool    `json:"shed_load"`
	Source       string  `json:"source,omitempty"`
	Warning      string  `json:"warning,omitempty"`
	Error        string  `json:"error,omitempty"`
}

// CheckProcessMemory reads /proc/self/status and evaluates RSS pressure. When
// limitBytes is zero, system memory total is used as a conservative fallback.
func CheckProcessMemory(limitBytes uint64) ProcessMemoryReport {
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return ProcessMemoryReport{
			ThresholdPct: DefaultProcessRSSShedThresholdPct,
			Source:       "/proc/self/status",
			Error:        err.Error(),
		}
	}
	if limitBytes == 0 {
		total, _ := readSystemMemory()
		limitBytes = total
	}
	return CheckProcessMemoryFromStatus(data, limitBytes, DefaultProcessRSSShedThresholdPct)
}

// CheckProcessMemoryFromStatus evaluates RSS pressure from injected proc-status
// bytes. It exists so tests never depend on host memory pressure.
func CheckProcessMemoryFromStatus(status []byte, limitBytes uint64, thresholdPct float64) ProcessMemoryReport {
	if thresholdPct <= 0 {
		thresholdPct = DefaultProcessRSSShedThresholdPct
	}
	report := ProcessMemoryReport{
		LimitBytes:   limitBytes,
		ThresholdPct: thresholdPct,
		Source:       "proc-status",
	}
	rss, err := ParseProcStatusRSS(status)
	if err != nil {
		report.Error = err.Error()
		return report
	}
	report.RSSBytes = rss
	if limitBytes == 0 {
		report.Error = "memory limit is zero"
		return report
	}
	report.UsedPct = float64(rss) / float64(limitBytes) * 100
	report.ShedLoad = report.UsedPct >= thresholdPct
	if report.ShedLoad {
		report.Warning = fmt.Sprintf("process RSS %.1f%% exceeds threshold %.1f%%", report.UsedPct, thresholdPct)
	}
	return report
}

// ParseProcStatusRSS extracts VmRSS from Linux /proc/<pid>/status bytes.
func ParseProcStatusRSS(status []byte) (uint64, error) {
	for line := range strings.SplitSeq(string(status), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "VmRSS:" {
			continue
		}
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse VmRSS %q: %w", fields[1], err)
		}
		unit := "kb"
		if len(fields) >= 3 {
			unit = strings.ToLower(fields[2])
		}
		switch unit {
		case "kb", "kib":
			return value * 1024, nil
		case "mb", "mib":
			return value * 1024 * 1024, nil
		case "b", "bytes":
			return value, nil
		default:
			return 0, fmt.Errorf("unsupported VmRSS unit %q", unit)
		}
	}
	return 0, fmt.Errorf("VmRSS not found")
}
