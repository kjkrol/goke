GO       = go
GOROOT  := $(shell go env GOROOT)

COMMIT_DATE := $(shell git log -1 --format=%cs)
COMMIT_HASH := $(shell git log -1 --format=%h)
DIRTY := $(shell git diff --quiet || echo "-dirty_$$(date +%H%M%S)")
RESULT_FILE := bench_results/bench_$(COMMIT_DATE)_$(COMMIT_HASH)$(DIRTY).txt

BENCH_COUNT ?= 4

.PHONY: setup generate bench bench-simd bench-save bench-save-simd bench-p95 test test-simd test-simd-emulated vet-simd
setup:
	go run internal/cmd/scripts/setup/setup_work.go

test:
	go test ./...

## test-simd: runs every test built with the simd experiment
test-simd:
	GOEXPERIMENT=simd go test ./...

## test-simd-emulated: runs every test built with the simd experiment and simd emulated: every copy is plain
test-simd-emulated:
	GOEXPERIMENT=simd GODEBUG=simd=0 go test ./...

## vet-simd: vets the simd build for amd64 and arm64, whatever this machine is
vet-simd:
	GOEXPERIMENT=simd GOARCH=amd64 go vet ./...
	GOEXPERIMENT=simd GOARCH=arm64 go vet ./...

bench:
	go test -bench=. -benchmem ./... -benchtime=10000x -count=1

## bench-simd: bench built with the simd experiment
bench-simd:
	GOEXPERIMENT=simd go test -bench=. -benchmem ./... -benchtime=10000x -count=1

bench-save:
	@mkdir -p bench_results
	go test -bench=. -benchmem -cpu=1 -count=7 ./bench/... > $(RESULT_FILE)
	@echo "Results saved into: $(RESULT_FILE)"

## bench-save-simd: bench-save built with the simd experiment, into a file marked -simd
bench-save-simd:
	@mkdir -p bench_results
	GOEXPERIMENT=simd go test -bench=. -benchmem -cpu=1 -count=7 ./bench/... > $(RESULT_FILE:.txt=-simd.txt)
	@echo "Results saved into: $(RESULT_FILE:.txt=-simd.txt)"

## bench-stats: Runs benchmarks multiple times and calculates P95/P99 latencies
bench-p95:
	@echo "Starting ultra-performance analysis (Count: $(BENCH_COUNT))..."
	@cd internal/cmd/scripts/bench && go run bench_parser.go $(BENCH_COUNT)
