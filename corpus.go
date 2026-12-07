package main

import (
	"bytes"
	"fmt"
	"math/rand"
)

const corpusSize = 1 << 20 // 1 MiB per corpus

type corpus struct {
	name string
	data []byte
}

func buildCorpora() []corpus {
	return []corpus{
		{"log-text", buildLogText(corpusSize)},
		{"json", buildJSON(corpusSize)},
		{"random", buildRandom(corpusSize)},
	}
}

// buildLogText produces repetitive, highly compressible log-like lines.
func buildLogText(n int) []byte {
	r := rand.New(rand.NewSource(1))
	var buf bytes.Buffer
	services := []string{"ingest", "wrapper", "bidder", "analytics"}
	statuses := []int{200, 200, 200, 404, 500}
	for buf.Len() < n {
		fmt.Fprintf(&buf, "2026-12-07T12:%02d:%02dZ INFO service=%s request_id=%08x status=%d latency_ms=%d\n",
			r.Intn(60), r.Intn(60), services[r.Intn(len(services))], r.Uint32(), statuses[r.Intn(len(statuses))], r.Intn(200))
	}
	return buf.Bytes()[:n]
}

// buildJSON produces moderately compressible structured records.
func buildJSON(n int) []byte {
	r := rand.New(rand.NewSource(2))
	var buf bytes.Buffer
	buf.WriteByte('[')
	for buf.Len() < n {
		if buf.Len() > 1 {
			buf.WriteByte(',')
		}
		fmt.Fprintf(&buf, `{"bidder":"bidder%d","cpm":%.4f,"width":%d,"height":%d,"win":%t}`,
			r.Intn(20), r.Float64()*10, []int{300, 728, 160}[r.Intn(3)], []int{250, 90, 600}[r.Intn(3)], r.Intn(2) == 0)
	}
	buf.WriteByte(']')
	return buf.Bytes()[:n]
}

// buildRandom produces incompressible data (worst case for every library).
func buildRandom(n int) []byte {
	r := rand.New(rand.NewSource(3))
	b := make([]byte, n)
	r.Read(b)
	return b
}
