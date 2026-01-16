#!/bin/bash
set -e

# Configuration
REQUESTS=${1:-10000}
CONCURRENCY=${2:-5}
OUTPUT_DIR="benchmark_results"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
RESULT_DIR="${OUTPUT_DIR}/${TIMESTAMP}"

echo "=== BP-Conf Benchmark ==="
echo "Requests: $REQUESTS"
echo "Concurrency: $CONCURRENCY"
echo "Output: $RESULT_DIR"
echo ""

# Create output directory
mkdir -p "$RESULT_DIR"

# Cleanup function
cleanup() {
    echo "Stopping services..."
    docker compose down -v 2>/dev/null || true
}
trap cleanup EXIT

# Export benchmark mode for all docker compose commands
export BENCHMARK_MODE=true

# Start services with benchmark mode
echo "Starting services with BENCHMARK_MODE=true..."
docker compose up -d --build 2>&1 | grep -E "(Built|Created|Started|Healthy)" || true

# Wait for all services to be healthy
echo "Waiting for services to be healthy..."
for i in {1..60}; do
    if docker compose ps 2>/dev/null | grep -q "unhealthy\|starting"; then
        sleep 2
    else
        break
    fi
done

# Verify services are up
echo ""
docker compose ps 2>/dev/null | grep -v "^time="
echo ""

# Clear any existing logs
docker compose logs --since=1s >/dev/null 2>&1 || true

# Force recreate gateway and sidecar to pick up BENCHMARK_MODE
echo "Recreating services with BENCHMARK_MODE=true..."
docker compose up -d --force-recreate gateway sidecar 2>&1 | grep -v "^time=" || true
sleep 3

# Verify benchmark mode is enabled
echo "Verifying BENCHMARK_MODE..."
docker compose exec -T sidecar printenv BENCHMARK_MODE 2>/dev/null || echo "Could not verify"
docker compose exec -T gateway printenv BENCHMARK_MODE 2>/dev/null || echo "Could not verify"
echo ""

# Run benchmark
echo "Running benchmark ($REQUESTS requests, $CONCURRENCY concurrent)..."
START_TIME=$(date +%s.%N)

# Run bench with custom parameters
docker compose run --rm \
    -e GATEWAY_URL=http://gateway:8545 \
    bench -n "$REQUESTS" -c "$CONCURRENCY" 2>&1 | tee "$RESULT_DIR/bench_output.txt"

END_TIME=$(date +%s.%N)

# Collect logs from all services
echo ""
echo "Collecting logs from all services..."
docker compose logs --no-log-prefix bor 2>/dev/null | grep -E 'request_id.*stage|stage.*request_id' > "$RESULT_DIR/bor_logs.txt" || true
docker compose logs --no-log-prefix sidecar 2>/dev/null | grep -E 'request_id.*stage|stage.*request_id' > "$RESULT_DIR/sidecar_logs.txt" || true
docker compose logs --no-log-prefix gateway 2>/dev/null | grep -E 'request_id.*stage|stage.*request_id' > "$RESULT_DIR/gateway_logs.txt" || true

# Combine all benchmark logs
cat "$RESULT_DIR/bench_output.txt" | grep -E 'request_id.*stage|stage.*request_id' > "$RESULT_DIR/bench_logs.txt" || true

# Create combined log file - extract JSON objects
cat "$RESULT_DIR/bor_logs.txt" \
    "$RESULT_DIR/sidecar_logs.txt" \
    "$RESULT_DIR/gateway_logs.txt" \
    "$RESULT_DIR/bench_logs.txt" 2>/dev/null | \
    grep -oE '\{"request_id"[^}]+\}|\{"stage"[^}]+\}' | \
    sort > "$RESULT_DIR/all_logs.json"

echo "Logs collected: $(wc -l < "$RESULT_DIR/all_logs.json") entries"

# Parse and create CSV
echo "Generating CSV..."
python3 << 'PYTHON_SCRIPT' - "$RESULT_DIR"
import json
import sys
import os
from collections import defaultdict

result_dir = sys.argv[1]
logs_file = os.path.join(result_dir, "all_logs.json")
csv_file = os.path.join(result_dir, "benchmark_data.csv")
summary_file = os.path.join(result_dir, "summary.txt")

# Stage order for latency calculation
STAGES = [
    "user_send",
    "gateway_recv",
    "gateway_send",
    "sidecar_recv",
    "bor_submit",
    "bor_response",
    "sidecar_send",
    "gateway_response_recv",
    "gateway_response_send",
    "user_recv"
]

# Parse logs
requests = defaultdict(dict)
with open(logs_file, 'r') as f:
    for line in f:
        line = line.strip()
        if not line:
            continue
        try:
            data = json.loads(line)
            req_id = data.get("request_id", "")
            stage = data.get("stage", "")
            ts = data.get("ts", 0)
            if req_id and stage and ts:
                requests[req_id][stage] = ts
        except json.JSONDecodeError:
            continue

print(f"Parsed {len(requests)} unique requests")

# Write CSV
with open(csv_file, 'w') as f:
    # Header
    headers = ["request_id"] + STAGES + ["total_latency_ms"] + [f"{STAGES[i]}_to_{STAGES[i+1]}_us" for i in range(len(STAGES)-1)]
    f.write(",".join(headers) + "\n")

    for req_id, stages in sorted(requests.items()):
        row = [req_id]

        # Add timestamps
        for stage in STAGES:
            row.append(str(stages.get(stage, "")))

        # Calculate total latency
        if "user_send" in stages and "user_recv" in stages:
            total_ms = (stages["user_recv"] - stages["user_send"]) / 1_000_000
            row.append(f"{total_ms:.3f}")
        else:
            row.append("")

        # Calculate stage-to-stage latencies (in microseconds)
        for i in range(len(STAGES) - 1):
            s1, s2 = STAGES[i], STAGES[i+1]
            if s1 in stages and s2 in stages:
                lat_us = (stages[s2] - stages[s1]) / 1000
                row.append(f"{lat_us:.1f}")
            else:
                row.append("")

        f.write(",".join(row) + "\n")

print(f"CSV written to {csv_file}")

# Calculate statistics
total_latencies = []
stage_latencies = defaultdict(list)

for req_id, stages in requests.items():
    if "user_send" in stages and "user_recv" in stages:
        total_ms = (stages["user_recv"] - stages["user_send"]) / 1_000_000
        total_latencies.append(total_ms)

    for i in range(len(STAGES) - 1):
        s1, s2 = STAGES[i], STAGES[i+1]
        if s1 in stages and s2 in stages:
            lat_us = (stages[s2] - stages[s1]) / 1000
            stage_latencies[f"{s1} → {s2}"].append(lat_us)

def calc_stats(values):
    if not values:
        return {"count": 0, "min": 0, "max": 0, "avg": 0, "p50": 0, "p95": 0, "p99": 0}
    values = sorted(values)
    n = len(values)
    return {
        "count": n,
        "min": values[0],
        "max": values[-1],
        "avg": sum(values) / n,
        "p50": values[int(n * 0.50)],
        "p95": values[int(n * 0.95)],
        "p99": values[int(n * 0.99)]
    }

# Write summary
with open(summary_file, 'w') as f:
    f.write("=" * 80 + "\n")
    f.write("BP-CONF BENCHMARK SUMMARY\n")
    f.write("=" * 80 + "\n\n")

    stats = calc_stats(total_latencies)
    f.write(f"Total Requests with Complete Data: {stats['count']}\n\n")

    f.write("END-TO-END LATENCY (ms)\n")
    f.write("-" * 40 + "\n")
    f.write(f"  Min:    {stats['min']:.3f} ms\n")
    f.write(f"  Avg:    {stats['avg']:.3f} ms\n")
    f.write(f"  P50:    {stats['p50']:.3f} ms\n")
    f.write(f"  P95:    {stats['p95']:.3f} ms\n")
    f.write(f"  P99:    {stats['p99']:.3f} ms\n")
    f.write(f"  Max:    {stats['max']:.3f} ms\n\n")

    f.write("LATENCY BREAKDOWN BY STAGE (µs)\n")
    f.write("-" * 80 + "\n")
    f.write(f"{'Stage Transition':<35} {'Count':>8} {'Min':>10} {'Avg':>10} {'P50':>10} {'P95':>10} {'P99':>10} {'Max':>10}\n")
    f.write("-" * 80 + "\n")

    for i in range(len(STAGES) - 1):
        key = f"{STAGES[i]} → {STAGES[i+1]}"
        s = calc_stats(stage_latencies[key])
        if s['count'] > 0:
            f.write(f"{key:<35} {s['count']:>8} {s['min']:>10.1f} {s['avg']:>10.1f} {s['p50']:>10.1f} {s['p95']:>10.1f} {s['p99']:>10.1f} {s['max']:>10.1f}\n")
        else:
            f.write(f"{key:<35} {'N/A':>8}\n")

    f.write("-" * 80 + "\n")

# Print summary to stdout
with open(summary_file, 'r') as f:
    print(f.read())

PYTHON_SCRIPT

echo ""
echo "Results saved to: $RESULT_DIR/"
echo "  - benchmark_data.csv  (full data)"
echo "  - summary.txt         (statistics)"
echo "  - *_logs.txt          (raw logs)"
echo ""

# Show CSV preview
echo "CSV Preview (first 5 rows):"
head -6 "$RESULT_DIR/benchmark_data.csv" | column -t -s,
echo ""
