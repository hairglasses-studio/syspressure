package syspressure

import (
	"strings"
	"testing"
)

func TestParseProcStatusRSS(t *testing.T) {
	t.Parallel()

	rss, err := ParseProcStatusRSS([]byte("Name:\tworker\nVmRSS:\t1234 kB\n"))
	if err != nil {
		t.Fatalf("ParseProcStatusRSS: %v", err)
	}
	if want := uint64(1234 * 1024); rss != want {
		t.Fatalf("rss = %d, want %d", rss, want)
	}
}

func TestParseProcStatusRSSMissingAndMalformed(t *testing.T) {
	t.Parallel()

	if _, err := ParseProcStatusRSS([]byte("Name:\tworker\n")); err == nil || !strings.Contains(err.Error(), "VmRSS not found") {
		t.Fatalf("missing VmRSS err = %v, want VmRSS not found", err)
	}
	if _, err := ParseProcStatusRSS([]byte("VmRSS:\tnope kB\n")); err == nil || !strings.Contains(err.Error(), "parse VmRSS") {
		t.Fatalf("malformed VmRSS err = %v, want parse error", err)
	}
}

func TestCheckProcessMemoryFromStatusThresholds(t *testing.T) {
	t.Parallel()

	limit := uint64(1000 * 1024)
	tests := []struct {
		name  string
		rssKB uint64
		want  bool
	}{
		{name: "below threshold", rssKB: 799, want: false},
		{name: "at threshold", rssKB: 800, want: true},
		{name: "above threshold", rssKB: 950, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := CheckProcessMemoryFromStatus([]byte("VmRSS:\t"+itoa64(tt.rssKB)+" kB\n"), limit, 80)
			if report.Error != "" {
				t.Fatalf("unexpected error: %s", report.Error)
			}
			if report.ShedLoad != tt.want {
				t.Fatalf("ShedLoad = %v, want %v (report=%+v)", report.ShedLoad, tt.want, report)
			}
		})
	}
}

func TestCheckProcessMemoryFromStatusZeroLimit(t *testing.T) {
	t.Parallel()

	report := CheckProcessMemoryFromStatus([]byte("VmRSS:\t100 kB\n"), 0, 80)
	if report.Error == "" {
		t.Fatalf("expected zero-limit error, got %+v", report)
	}
	if report.ShedLoad {
		t.Fatalf("ShedLoad = true with zero limit, want false")
	}
}

func itoa64(v uint64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
