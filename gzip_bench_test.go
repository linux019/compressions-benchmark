package main

// Benchmarks gzip compression across four implementations:
//   - compress/gzip               (stdlib)
//   - github.com/klauspost/compress/gzip  (drop-in, pure Go)
//   - github.com/4kills/go-libdeflate/v2  (cgo binding to libdeflate)
//   - github.com/vahid-sohrabloo/fastcompress/gzip (pure Go port of libdeflate)
//
// Run with: go test -bench=. -benchmem ./...

import "testing"

func BenchmarkCompress(b *testing.B) {
	for _, c := range buildCorpora() {
		c := c
		b.Run(c.name, func(b *testing.B) {
			for _, e := range newEngines() {
				e := e
				defer e.Close()
				b.Run(e.Name, func(b *testing.B) {
					size := e.CompressedSize(c.data)

					b.ReportAllocs()
					b.SetBytes(int64(len(c.data)))
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						e.Compress(c.data)
					}
					b.StopTimer()

					reportRatio(b, len(c.data), size)
					b.ReportMetric(measureAllocsPerOp(func() { e.Compress(c.data) }), "op-allocs")
				})
			}
		})
	}
}

func reportRatio(b *testing.B, origSize, compressedSize int) {
	b.ReportMetric(float64(compressedSize)/float64(origSize)*100, "%size")
}
