package main

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

// iterations is the number of compress calls timed per corpus/library pair.
const iterations = 50

func main() {
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "CORPUS\tLIBRARY\tMB/S\t%SIZE\tOP-ALLOCS")

	for _, c := range buildCorpora() {
		for _, e := range newEngines() {
			mbPerSec, percentSize, allocsPerOp := measure(e, c.data)
			fmt.Fprintf(tw, "%s\t%s\t%.2f\t%.3f\t%.2f\n", c.name, e.Name, mbPerSec, percentSize, allocsPerOp)
			e.Close()
		}
	}

	tw.Flush()
}

// measure runs e against data and reports throughput, compression ratio, and
// steady-state allocations per compress call.
func measure(e Engine, data []byte) (mbPerSec, percentSize, allocsPerOp float64) {
	compressedSize := e.CompressedSize(data)
	percentSize = float64(compressedSize) / float64(len(data)) * 100

	e.Compress(data) // warm up
	start := time.Now()
	for i := 0; i < iterations; i++ {
		e.Compress(data)
	}
	elapsed := time.Since(start)
	mbPerSec = float64(len(data)) * iterations / elapsed.Seconds() / (1 << 20)

	allocsPerOp = measureAllocsPerOp(func() { e.Compress(data) })
	return
}
