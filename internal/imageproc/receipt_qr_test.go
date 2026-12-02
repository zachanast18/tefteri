package imageproc

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func TestProcessReceiptQR(t *testing.T) {
	const link = "https://example.gr/receipt?id=123&code=abc"
	bits, err := qrcode.NewQRCodeWriter().Encode(link, gozxing.BarcodeFormat_QR_CODE, 180, 180, nil)
	if err != nil {
		t.Fatal(err)
	}
	photo := image.NewGray(image.Rect(0, 0, 800, 1400))
	draw.Draw(photo, photo.Bounds(), image.White, image.Point{}, draw.Src)
	for y := 0; y < bits.GetHeight(); y++ {
		for x := 0; x < bits.GetWidth(); x++ {
			if bits.Get(x, y) {
				photo.SetGray(300+x, 1100+y, color.Gray{})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, photo); err != nil {
		t.Fatal(err)
	}
	got, err := ProcessReceipt(&buf, 1<<20, 2000, 500, true)
	if err != nil {
		t.Fatal(err)
	}
	if got.ReceiptURL != link {
		t.Fatalf("receipt URL = %q", got.ReceiptURL)
	}
	if got.Height != 500 || len(got.OCRData) == 0 {
		t.Fatalf("stored height = %d, OCR image bytes = %d", got.Height, len(got.OCRData))
	}
	// Simulate a failed thermal printer column through the left finder squares.
	for y := 1100; y < 1280; y++ {
		photo.SetGray(335, y, color.Gray{Y: 255})
	}
	if got := decodeReceiptQR(photo); got != link {
		t.Fatalf("striped receipt URL = %q", got)
	}
}

func TestReceiptURL(t *testing.T) {
	for _, raw := range []string{
		"javascript:alert(1)", "//example.gr/receipt", "https://user@example.gr",
		"https://example.gr\\@other.gr", "https://example.gr/\nreceipt",
	} {
		if got := receiptURL(raw); got != "" {
			t.Errorf("receiptURL(%q) = %q", raw, got)
		}
	}
}

func TestFaintThermalContrastAndCornerQR(t *testing.T) {
	// Faint thermal ink (Y=195) on bright paper (Y=240) must remain dark after receiptOCRImage.
	faint := image.NewGray(image.Rect(0, 0, 200, 200))
	draw.Draw(faint, faint.Bounds(), &image.Uniform{color.Gray{Y: 240}}, image.Point{}, draw.Src)
	for y := 60; y < 120; y++ {
		for x := 60; x < 140; x++ {
			faint.SetGray(x, y, color.Gray{Y: 195})
		}
	}
	ocrImg := receiptOCRImage(faint)
	ink := color.GrayModel.Convert(ocrImg.At(90, 90)).(color.Gray).Y
	paper := color.GrayModel.Convert(ocrImg.At(10, 10)).(color.Gray).Y
	if ink >= paper-40 {
		t.Fatalf("faint thermal ink erased: ink=%d paper=%d", ink, paper)
	}

	// Bottom-left corner QR should decode via footer corner crop.
	const link = "https://www1.aade.gr/tameiakes/myweb/q1.php?sig=abc123"
	bits, err := qrcode.NewQRCodeWriter().Encode(link, gozxing.BarcodeFormat_QR_CODE, 160, 160, nil)
	if err != nil {
		t.Fatal(err)
	}
	corner := image.NewGray(image.Rect(0, 0, 900, 1400))
	draw.Draw(corner, corner.Bounds(), image.White, image.Point{}, draw.Src)
	for y := 0; y < bits.GetHeight(); y++ {
		for x := 0; x < bits.GetWidth(); x++ {
			if bits.Get(x, y) {
				corner.SetGray(40+x, 1180+y, color.Gray{})
			}
		}
	}
	if got := decodeReceiptQR(corner); got != link {
		t.Fatalf("corner QR = %q, want %q", got, link)
	}
}
