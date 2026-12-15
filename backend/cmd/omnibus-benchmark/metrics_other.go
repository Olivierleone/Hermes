//go:build !linux

package main

func processMetrics() (cpu uint64, rss uint64, ok bool)         { return 0, 0, false }
func cpuPercent(start, end uint64, wallSeconds float64) float64 { return 0 }
