// Command omnibus-benchmark measures an optional OCR worker and, optionally,
// a local reader HTTP endpoint while both run on the same machine. It never
// opens or changes a comic archive.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"hermes/internal/benchmarkstats"
	"hermes/internal/omnibus"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	ocrBin := flag.String("ocr-bin", "", "optional OCR worker executable; receives one JPEG on stdin")
	ocrArgs := flag.String("ocr-args", "", "fixed OCR worker arguments (space separated; no shell)")
	ocrMode := flag.String("ocr-mode", "oneshot", "OCR worker mode: oneshot or persistent")
	iterations := flag.Int("iterations", 20, "OCR requests")
	concurrency := flag.Int("concurrency", 1, "maximum concurrent OCR requests")
	regions := flag.Int("regions", 1, "OCR regions per measured cover (use 2 for V4-C upper corners)")
	readerURL := flag.String("reader-url", "", "optional local reader endpoint to probe concurrently")
	readerRequests := flag.Int("reader-requests", 100, "reader requests when -reader-url is set")
	flag.Parse()
	if *iterations < 1 || *iterations > 10000 || *concurrency < 1 || *concurrency > 64 || *regions < 1 || *regions > 2 || (*ocrMode != "oneshot" && *ocrMode != "persistent") || *readerRequests < 0 || *readerRequests > 10000 {
		fmt.Fprintln(os.Stderr, "iterations, concurrency or reader-requests out of bounds")
		os.Exit(2)
	}

	start := time.Now()
	startCPU, startRSS, metricsOK := processMetrics()
	var wg sync.WaitGroup
	var readerDurations []float64
	var readerFailures atomic.Int64
	if *readerURL != "" && *readerRequests > 0 {
		readerDurations = make([]float64, 0, *readerRequests)
		var mu sync.Mutex
		for i := 0; i < *readerRequests; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				requestStart := time.Now()
				response, err := http.Get(*readerURL)
				elapsed := time.Since(requestStart).Seconds() * 1000
				if err != nil {
					readerFailures.Add(1)
					return
				}
				response.Body.Close()
				mu.Lock()
				readerDurations = append(readerDurations, elapsed)
				mu.Unlock()
			}()
		}
	}

	if *ocrBin != "" {
		_ = os.Setenv("HERMES_OCR_BIN", *ocrBin)
		_ = os.Setenv("HERMES_OCR_ARGS", *ocrArgs)
		_ = os.Setenv("HERMES_OCR_MODE", *ocrMode)
		provider := omnibus.NewConfiguredOCR()
		payload := benchmarkPayload()
		latencies := make([]float64, 0, *iterations)
		cold := make([]float64, 0, 1)
		warm := make([]float64, 0, *iterations)
		jobs := make(chan struct{})
		var mu sync.Mutex
		var completed atomic.Int64
		for worker := 0; worker < *concurrency; worker++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range jobs {
					requestStart := time.Now()
					var err error
					for region := 0; region < *regions; region++ {
						_, err = provider.Recognize(context.Background(), omnibus.OCRRequest{Page: 1, Image: payload})
						if err != nil {
							break
						}
					}
					if err != nil {
						fmt.Fprintf(os.Stderr, "ocr request failed: %v\n", err)
						continue
					}
					elapsed := time.Since(requestStart).Seconds() * 1000
					mu.Lock()
					latencies = append(latencies, elapsed)
					if completed.Add(1) == 1 {
						cold = append(cold, elapsed)
					} else {
						warm = append(warm, elapsed)
					}
					mu.Unlock()
				}
			}()
		}
		for i := 0; i < *iterations; i++ {
			jobs <- struct{}{}
		}
		close(jobs)
		wg.Wait()
		fmt.Printf("ocr_ms=%s cold_ms=%s warm_ms=%s throughput_per_sec=%.2f\n", summaryJSON(latencies), summaryJSON(cold), summaryJSON(warm), float64(len(latencies))/time.Since(start).Seconds())
	} else {
		fmt.Println("ocr=skipped (no -ocr-bin supplied; no inference claim)")
	}
	wg.Wait()
	if *readerURL != "" {
		fmt.Printf("reader_ms=%s failures=%d\n", summaryJSON(readerDurations), readerFailures.Load())
	} else {
		fmt.Println("reader=skipped (supply a disposable local -reader-url)")
	}
	endCPU, endRSS, endMetricsOK := processMetrics()
	if metricsOK && endMetricsOK {
		wall := time.Since(start).Seconds()
		fmt.Printf("process_cpu_percent=%.2f peak_rss_kb=%d\n", cpuPercent(startCPU, endCPU, wall), max(startRSS, endRSS))
	} else {
		fmt.Println("process_metrics=unavailable (Linux /proc metrics are required)")
	}
}

func benchmarkPayload() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 640, 960))
	for y := 0; y < 960; y++ {
		for x := 0; x < 640; x++ {
			img.Set(x, y, color.RGBA{R: uint8((x + y) % 255), G: uint8(y % 255), B: uint8(x % 255), A: 255})
		}
	}
	var data bytes.Buffer
	_ = jpeg.Encode(&data, img, &jpeg.Options{Quality: 82})
	return data.Bytes()
}

func summaryJSON(values []float64) string {
	data, _ := json.Marshal(benchmarkstats.Summarize(values))
	return string(data)
}

func max(a, b uint64) uint64 {
	if a > b {
		return a
	}
	return b
}
