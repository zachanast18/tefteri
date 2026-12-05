package imageproc

import (
	"image"
	"image/color"
	"testing"
)

// Keep the thermal-column repair pixel-identical across color models, cropped
// origins, and edges so performance changes cannot erase a previously read QR.
func TestRepairQRColumnsPixels(t *testing.T) {
	rgba := image.NewRGBA(image.Rect(7, 11, 40, 37))
	gray := image.NewGray(rgba.Bounds())
	ycbcr := image.NewYCbCr(rgba.Bounds(), image.YCbCrSubsampleRatio420)
	for i := range rgba.Pix {
		rgba.Pix[i] = uint8(i * 37)
	}
	for i := range gray.Pix {
		gray.Pix[i] = uint8(i * 71)
	}
	for i := range ycbcr.Y {
		ycbcr.Y[i] = uint8(i * 53)
	}
	for i := range ycbcr.Cb {
		ycbcr.Cb[i], ycbcr.Cr[i] = uint8(i*17), uint8(i*29)
	}
	crop := image.Rect(10, 14, 35, 32)
	for _, src := range []image.Image{rgba, gray, ycbcr, rgba.SubImage(crop), gray.SubImage(crop), ycbcr.SubImage(crop), image.NewGray(image.Rect(2, 3, 3, 4))} {
		for radius := 1; radius <= 3; radius++ {
			got := repairQRColumns(src, radius)
			b := src.Bounds()
			for y := 0; y < b.Dy(); y++ {
				for x := 0; x < b.Dx(); x++ {
					var want uint8
					for dx := -radius; dx <= radius; dx++ {
						middle := max(0, min(b.Dx()-1, x+dx))
						ink := uint8(255)
						for inner := -radius; inner <= radius; inner++ {
							v := color.GrayModel.Convert(src.At(b.Min.X+max(0, min(b.Dx()-1, middle+inner)), b.Min.Y+y)).(color.Gray).Y
							ink = min(ink, v)
						}
						want = max(want, ink)
					}
					if got.GrayAt(x, y).Y != want {
						t.Fatalf("%T radius %d at %d,%d: got %d want %d", src, radius, x, y, got.GrayAt(x, y).Y, want)
					}
				}
			}
		}
	}
}
