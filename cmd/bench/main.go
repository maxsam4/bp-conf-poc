package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/user/bp-confs/internal/types"
)

type BenchResult struct {
	TotalRequests    int
	SuccessCount     int
	FailCount        int
	TotalDuration    time.Duration
	AvgLatency       time.Duration
	MinLatency       time.Duration
	MaxLatency       time.Duration
	RequestsPerSec   float64
}

func main() {
	gatewayURL := flag.String("url", "http://localhost:8545", "gateway URL")
	concurrency := flag.Int("c", 1, "number of concurrent requests")
	totalRequests := flag.Int("n", 10, "total number of requests")
	flag.Parse()

	// Override from env
	if envURL := os.Getenv("GATEWAY_URL"); envURL != "" {
		*gatewayURL = envURL
	}

	fmt.Printf("Benchmarking %s with %d requests, %d concurrent\n", *gatewayURL, *totalRequests, *concurrency)

	result := runBenchmark(*gatewayURL, *totalRequests, *concurrency)

	fmt.Println("\n=== Results ===")
	fmt.Printf("Total Requests:  %d\n", result.TotalRequests)
	fmt.Printf("Successful:      %d\n", result.SuccessCount)
	fmt.Printf("Failed:          %d\n", result.FailCount)
	fmt.Printf("Total Duration:  %v\n", result.TotalDuration)
	fmt.Printf("Avg Latency:     %v\n", result.AvgLatency)
	fmt.Printf("Min Latency:     %v\n", result.MinLatency)
	fmt.Printf("Max Latency:     %v\n", result.MaxLatency)
	fmt.Printf("Requests/sec:    %.2f\n", result.RequestsPerSec)
}

func runBenchmark(url string, totalReqs, concurrency int) BenchResult {
	var wg sync.WaitGroup
	latencies := make(chan time.Duration, totalReqs)
	errors := make(chan error, totalReqs)

	reqPerWorker := totalReqs / concurrency
	remainder := totalReqs % concurrency

	start := time.Now()

	for i := 0; i < concurrency; i++ {
		reqs := reqPerWorker
		if i < remainder {
			reqs++
		}

		wg.Add(1)
		go func(numReqs int) {
			defer wg.Done()
			for j := 0; j < numReqs; j++ {
				requestID := fmt.Sprintf("bench-%d-%d", i, j)
				types.LogBenchmark(requestID, types.StageUserSend)

				latency, err := sendRequest(url, requestID)

				types.LogBenchmark(requestID, types.StageUserRecv)

				if err != nil {
					errors <- err
				} else {
					latencies <- latency
				}
			}
		}(reqs)
	}

	wg.Wait()
	close(latencies)
	close(errors)

	totalDuration := time.Since(start)

	// Collect results
	var result BenchResult
	result.TotalRequests = totalReqs
	result.TotalDuration = totalDuration
	result.MinLatency = time.Hour // Start high

	var totalLatency time.Duration
	for lat := range latencies {
		result.SuccessCount++
		totalLatency += lat
		if lat < result.MinLatency {
			result.MinLatency = lat
		}
		if lat > result.MaxLatency {
			result.MaxLatency = lat
		}
	}

	for range errors {
		result.FailCount++
	}

	if result.SuccessCount > 0 {
		result.AvgLatency = totalLatency / time.Duration(result.SuccessCount)
	}

	result.RequestsPerSec = float64(totalReqs) / totalDuration.Seconds()

	return result
}

func sendRequest(url, requestID string) (time.Duration, error) {
	// Generate fake raw tx (random bytes)
	rawTx := make([]byte, 100)
	rand.Read(rawTx)
	txHex := "0x" + hex.EncodeToString(rawTx)

	reqBody := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "bpconf_sendRawTransaction",
		"params":  []string{txHex},
	}

	body, _ := json.Marshal(reqBody)

	start := time.Now()
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	latency := time.Since(start)

	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var rpcResp map[string]interface{}
	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		return latency, err
	}

	if rpcResp["error"] != nil {
		return latency, fmt.Errorf("RPC error: %v", rpcResp["error"])
	}

	return latency, nil
}
