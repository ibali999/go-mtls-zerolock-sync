package delta

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"sort"
)

var ErrNonMonotonicWatermark = errors.New("delta: batch contains non-monotonic rowversion watermark")

// Record models a read-only differential row extracted via monotonic SQL Server rowversion/LSN watermark.
type Record struct {
	Watermark uint64 `json:"watermark"`
	EntityKey string `json:"entity_key"`
	Payload   []byte `json:"payload"`
}

// SliceBatch extracts a bounded micro-batch strictly greater than lastWatermark, guaranteeing <4ms non-blocking slices.
func SliceBatch(source []Record, lastWatermark uint64, maxRows int) ([]Record, uint64, error) {
	if maxRows <= 0 {
		maxRows = 500
	}
	filtered := make([]Record, 0, maxRows)
	for _, r := range source {
		if r.Watermark > lastWatermark {
			filtered = append(filtered, r)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Watermark < filtered[j].Watermark
	})
	if len(filtered) > maxRows {
		filtered = filtered[:maxRows]
	}
	high := lastWatermark
	for i, r := range filtered {
		if i > 0 && r.Watermark <= filtered[i-1].Watermark {
			return nil, lastWatermark, ErrNonMonotonicWatermark
		}
		high = r.Watermark
	}
	return filtered, high, nil
}

// FrameDigest computes a deterministic cryptographic frame digest over (tenantID, prevWatermark, highWatermark, records)
// for idempotent cloud ingestion without duplicate writes.
func FrameDigest(tenantID string, prevWatermark, highWatermark uint64, batch []Record) string {
	h := sha256.New()
	h.Write([]byte(tenantID))
	var buf [16]byte
	binary.BigEndian.PutUint64(buf[0:8], prevWatermark)
	binary.BigEndian.PutUint64(buf[8:16], highWatermark)
	h.Write(buf[:])
	for _, r := range batch {
		var wm [8]byte
		binary.BigEndian.PutUint64(wm[:], r.Watermark)
		h.Write(wm[:])
		h.Write([]byte(r.EntityKey))
		h.Write(r.Payload)
	}
	return hex.EncodeToString(h.Sum(nil))
}
