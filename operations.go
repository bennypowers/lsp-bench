/*
Copyright © 2025 Benny Powers <web@bennypowers.com>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.
*/

package main

import (
	"sort"
	"time"
)

func benchmarkInitialization(client *LSPClient) OperationResult {
	// Only run once
	start := time.Now()
	client.Initialize()
	elapsed := time.Since(start)

	return OperationResult{
		Name:       "initialize",
		AvgLatency: elapsed,
		MinLatency: elapsed,
		MaxLatency: elapsed,
		P50Latency: elapsed,
		P95Latency: elapsed,
		P99Latency: elapsed,
		Iterations: 1,
	}
}

func benchmarkHover(client *LSPClient, uri string, pos Position, iterations int) OperationResult {
	latencies := make([]time.Duration, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		client.Hover(uri, pos.Line, pos.Character)
		latencies[i] = time.Since(start)
	}

	return computeStats("hover", latencies)
}

func benchmarkCompletion(client *LSPClient, uri string, pos Position, iterations int) OperationResult {
	latencies := make([]time.Duration, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		client.Completion(uri, pos.Line, pos.Character)
		latencies[i] = time.Since(start)
	}

	return computeStats("completion", latencies)
}

func benchmarkDiagnostics(client *LSPClient, uri string, iterations int) OperationResult {
	latencies := make([]time.Duration, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		client.Diagnostic(uri)
		latencies[i] = time.Since(start)
	}

	return computeStats("diagnostics", latencies)
}

func benchmarkDefinition(client *LSPClient, uri string, pos Position, iterations int) OperationResult {
	latencies := make([]time.Duration, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		client.Definition(uri, pos.Line, pos.Character)
		latencies[i] = time.Since(start)
	}

	return computeStats("definition", latencies)
}

func computeStats(name string, latencies []time.Duration) OperationResult {
	if len(latencies) == 0 {
		return OperationResult{Name: name}
	}

	// Sort for percentile calculations
	sorted := make([]time.Duration, len(latencies))
	copy(sorted, latencies)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] < sorted[j]
	})

	// Calculate average
	var sum time.Duration
	for _, d := range latencies {
		sum += d
	}
	avg := sum / time.Duration(len(latencies))

	// Calculate percentiles
	p50 := sorted[len(sorted)*50/100]
	p95 := sorted[len(sorted)*95/100]
	p99 := sorted[len(sorted)*99/100]

	return OperationResult{
		Name:       name,
		AvgLatency: avg,
		MinLatency: sorted[0],
		MaxLatency: sorted[len(sorted)-1],
		P50Latency: p50,
		P95Latency: p95,
		P99Latency: p99,
		Iterations: len(latencies),
	}
}

func getMemoryStats(client *LSPClient, uri string) MemoryStats {
	idle, _ := client.GetProcessMemory()

	// Do some operations to load the server
	for i := 0; i < 10; i++ {
		client.Hover(uri, 2, 4)
	}

	underLoad, _ := client.GetProcessMemory()

	return MemoryStats{
		Idle:      idle,
		UnderLoad: underLoad,
	}
}
