package delta

import (
	"fmt"
	"testing"
)

func TestSliceBatchAndDeterministicFrameDigest(t *testing.T) {
	src := []Record{
		{Watermark: 101, EntityKey: "SKU-01", Payload: []byte(`{"qty":40}`)},
		{Watermark: 105, EntityKey: "SKU-02", Payload: []byte(`{"qty":12}`)},
		{Watermark: 103, EntityKey: "SKU-03", Payload: []byte(`{"qty":88}`)},
	}
	batch, high, err := SliceBatch(src, 101, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch) != 2 || batch[0].Watermark != 103 || high != 105 {
		t.Fatalf("unexpected batch ordering or watermark: len=%d high=%d", len(batch), high)
	}
	d1 := FrameDigest("tenant-baghdad-01", 101, high, batch)
	d2 := FrameDigest("tenant-baghdad-01", 101, high, batch)
	if d1 != d2 || len(d1) != 64 {
		t.Fatalf("expected deterministic 64-hex SHA-256 frame digest, got %s", d1)
	}
}

func BenchmarkSliceBatch500(b *testing.B) {
	src := make([]Record, 2000)
	for i := range src {
		src[i] = Record{
			Watermark: uint64(i + 1),
			EntityKey: fmt.Sprintf("SKU-%05d", i),
			Payload:   []byte(`{"batch":"B2027","qty":120}`),
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = SliceBatch(src, 1000, 500)
	}
}
