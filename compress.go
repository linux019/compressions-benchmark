package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"runtime"

	libdeflate "github.com/4kills/go-libdeflate/v2"
	kgzip "github.com/klauspost/compress/gzip"
	fgzip "github.com/vahid-sohrabloo/fastcompress/gzip"
)

// Engine wraps a gzip implementation behind a uniform interface so the same
// corpus can be driven by the benchmark suite or by the standalone report in
// main.go.
type Engine struct {
	Name string
	// Compress performs one gzip compression of data, discarding the output.
	Compress func(data []byte)
	// CompressedSize returns the size of data after gzip compression.
	CompressedSize func(data []byte) int
	// Close releases any resources held by the engine (e.g. cgo memory).
	Close func()
}

func newEngines() []Engine {
	return []Engine{
		newStdlibEngine(),
		newKlauspostEngine(),
		newLibdeflateEngine(),
		newFastcompressEngine(),
	}
}

func newStdlibEngine() Engine {
	w, err := gzip.NewWriterLevel(io.Discard, gzip.DefaultCompression)
	if err != nil {
		panic(err)
	}
	return Engine{
		Name: "stdlib",
		Compress: func(data []byte) {
			w.Reset(io.Discard)
			if _, err := w.Write(data); err != nil {
				panic(err)
			}
			if err := w.Close(); err != nil {
				panic(err)
			}
		},
		CompressedSize: func(data []byte) int {
			var buf bytes.Buffer
			cw, _ := gzip.NewWriterLevel(&buf, gzip.DefaultCompression)
			cw.Write(data)
			cw.Close()
			return buf.Len()
		},
		Close: func() {},
	}
}

func newKlauspostEngine() Engine {
	w, err := kgzip.NewWriterLevel(io.Discard, kgzip.DefaultCompression)
	if err != nil {
		panic(err)
	}
	return Engine{
		Name: "klauspost",
		Compress: func(data []byte) {
			w.Reset(io.Discard)
			if _, err := w.Write(data); err != nil {
				panic(err)
			}
			if err := w.Close(); err != nil {
				panic(err)
			}
		},
		CompressedSize: func(data []byte) int {
			var buf bytes.Buffer
			cw, _ := kgzip.NewWriterLevel(&buf, kgzip.DefaultCompression)
			cw.Write(data)
			cw.Close()
			return buf.Len()
		},
		Close: func() {},
	}
}

func newFastcompressEngine() Engine {
	w, err := fgzip.NewWriterLevel(io.Discard, fgzip.DefaultCompression)
	if err != nil {
		panic(err)
	}
	return Engine{
		Name: "fastcompress",
		Compress: func(data []byte) {
			w.Reset(io.Discard)
			if _, err := w.Write(data); err != nil {
				panic(err)
			}
			if err := w.Close(); err != nil {
				panic(err)
			}
		},
		CompressedSize: func(data []byte) int {
			var buf bytes.Buffer
			cw, _ := fgzip.NewWriterLevel(&buf, fgzip.DefaultCompression)
			cw.Write(data)
			cw.Close()
			return buf.Len()
		},
		Close: func() {},
	}
}

func newLibdeflateEngine() Engine {
	c, err := libdeflate.NewCompressorLevel(libdeflate.DefaultCompressionLevel)
	if err != nil {
		panic(err)
	}

	var out []byte
	ensureBuf := func(data []byte) {
		need := c.WorstCaseCompressedSize(len(data), libdeflate.ModeGzip)
		if len(out) < need {
			out = make([]byte, need)
		}
	}

	return Engine{
		Name: "libdeflate",
		Compress: func(data []byte) {
			ensureBuf(data)
			if _, _, err := c.Compress(data, out, libdeflate.ModeGzip); err != nil {
				panic(err)
			}
		},
		CompressedSize: func(data []byte) int {
			ensureBuf(data)
			n, _, err := c.Compress(data, out, libdeflate.ModeGzip)
			if err != nil {
				panic(err)
			}
			return n
		},
		Close: func() { c.Close() },
	}
}

// measureAllocsPerOp reports allocations/op with decimal precision: the
// default b.ReportAllocs (integer allocs/op) rounds a near-zero steady-state
// rate down to a misleading 0.
func measureAllocsPerOp(f func()) float64 {
	const runs = 50
	f() // warm up so steady-state allocation behavior is measured
	var start, end runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&start)
	for i := 0; i < runs; i++ {
		f()
	}
	runtime.ReadMemStats(&end)
	return float64(end.Mallocs-start.Mallocs) / float64(runs)
}
