//go:build linux

package main

import (
	"os"
	"strconv"
	"strings"
)

func processMetrics() (cpu uint64, rss uint64, ok bool) {
	status, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0, 0, false
	}
	for _, line := range strings.Split(string(status), "\n") {
		if strings.HasPrefix(line, "VmHWM:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				rss, _ = strconv.ParseUint(fields[1], 10, 64)
			}
		}
	}
	stat, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return 0, rss, false
	}
	fields := strings.Fields(string(stat))
	if len(fields) < 17 {
		return 0, rss, false
	}
	user, e1 := strconv.ParseUint(fields[13], 10, 64)
	system, e2 := strconv.ParseUint(fields[14], 10, 64)
	if e1 != nil || e2 != nil {
		return 0, rss, false
	}
	return user + system, rss, true
}

func cpuPercent(start, end uint64, wallSeconds float64) float64 {
	if end < start || wallSeconds <= 0 {
		return 0
	}
	// Linux exposes process CPU time in USER_HZ ticks. Supported Linux AMD64
	// deployments use the conventional 100 USER_HZ value.
	const userHz = 100.0
	return (float64(end-start) / userHz / wallSeconds) * 100
}
