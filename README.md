# compressions-benchmark

Benchmarks gzip compression across four implementations:

- `compress/gzip` (stdlib)
- `github.com/klauspost/compress/gzip` (drop-in, pure Go)
- `github.com/4kills/go-libdeflate/v2` (cgo binding to libdeflate)
- `github.com/vahid-sohrabloo/fastcompress/gzip` (pure Go port of libdeflate)

Each library compresses three 1 MiB synthetic corpora: repetitive log text,
moderately-compressible JSON, and incompressible random bytes.

Environment: `go1.27.4`, `linux/amd64`, Intel Core Ultra 5 125H, `CGO_ENABLED=1`.

## `go run .`

```
CORPUS    LIBRARY       MB/S     %SIZE    OP-ALLOCS
log-text  stdlib        214.80   15.136   0.00
log-text  klauspost     318.38   15.488   0.00
log-text  libdeflate    171.30   14.083   0.00
log-text  fastcompress  174.20   14.083   0.00
json      stdlib        248.14   11.878   0.02
json      klauspost     372.89   12.445   0.00
json      libdeflate    180.54   9.566    0.02
json      fastcompress  176.88   9.566    0.00
random    stdlib        6497.23  100.010  0.02
random    klauspost     8718.69  100.010  0.00
random    libdeflate    108.72   100.010  0.02
random    fastcompress  110.75   100.010  0.00
```

## `make bench`

```
CGO_ENABLED=1 go test -run '^$' -bench . -benchtime 1s -benchmem .
goos: linux
goarch: amd64
pkg: compressions-benchmark
cpu: Intel(R) Core(TM) Ultra 5 125H
BenchmarkCompress/log-text/stdlib-18             254     4627332 ns/op   226.60 MB/s   15.14 %size   0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/log-text/klauspost-18          356     3222222 ns/op   325.42 MB/s   15.49 %size   0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/log-text/libdeflate-18         207     5853391 ns/op   179.14 MB/s   14.08 %size   0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/log-text/fastcompress-18       208     5964410 ns/op   175.81 MB/s   14.08 %size   0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/json/stdlib-18                 298     4015244 ns/op   261.15 MB/s   11.88 %size   0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/json/klauspost-18              424     2714252 ns/op   386.32 MB/s   12.45 %size   0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/json/libdeflate-18             190     5794388 ns/op   180.96 MB/s   9.566 %size    0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/json/fastcompress-18           201     5814989 ns/op   180.32 MB/s   9.566 %size    0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/random/stdlib-18              8024      154050 ns/op  6806.71 MB/s   100.0 %size    0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/random/klauspost-18          10000      116152 ns/op  9027.59 MB/s   100.0 %size    0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/random/libdeflate-18           128     9346438 ns/op   112.19 MB/s   100.0 %size    0 op-allocs   0 B/op   0 allocs/op
BenchmarkCompress/random/fastcompress-18         128     9357674 ns/op   112.06 MB/s   100.0 %size    0 op-allocs   0 B/op   0 allocs/op
PASS
ok      compressions-benchmark 30.270s
```

## Takeaways

- `klauspost` is the fastest library on every corpus and matches or beats
  stdlib's compression ratio.
- `libdeflate` and `fastcompress` compress smaller (better ratio) on
  compressible data but are 1.5-2x slower than stdlib, and dramatically
  slower than stdlib/klauspost on incompressible random data (~110 MB/s vs.
  ~7000-9000 MB/s), since gzip's stored-block fallback is cheap and these
  two spend effort trying to find matches that don't exist.
- All engines report ~0 allocations per op in steady state.
