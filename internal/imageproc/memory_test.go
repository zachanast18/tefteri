package imageproc

import (
	"image"
	"runtime"
	"testing"
)

func TestReceiptScalingMemoryBound(t *testing.T) {
	// A phone photo must not need a full-height float64 intermediate buffer.
	// The application shares a 512 MiB container with the OCR subprocess.
	src := image.NewGray(image.Rect(0, 0, 3072, 4080))
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := resize(src, 1600)
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(src)
	if got.Bounds().Dy() != 1600 {
		t.Fatalf("unexpected output bounds: %v", got.Bounds())
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 32<<20 {
		t.Fatalf("phone photo scaling allocated %d MiB; budget is 32 MiB", used>>20)
	}
}

func TestOCRWideningMemoryBound(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 1000, 2300))
	data, err := encodeJPEG(src, 95)
	if err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got, err := WidenReceiptForOCR(data)
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 {
		t.Fatal("missing widened image")
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 32<<20 {
		t.Fatalf("OCR widening allocated %d MiB; budget is 32 MiB", used>>20)
	}
}
