package imageproc

import (
	"image"
	"image/color"
	"net/url"
	"strings"
	"unicode"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func decodeReceiptQR(img image.Image) string {
	// Try the footer first so a header or a logo doesn't obscure the receipt QR.
	var views []image.Image
	if cropper, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		bounds := img.Bounds()
		footer := bounds
		footer.Min.Y += bounds.Dy() / 2
		views = append(views, cropper.SubImage(footer))
		center := footer
		center.Min.X += bounds.Dx() / 4
		center.Max.X -= bounds.Dx() / 4
		center.Min.Y += bounds.Dy() / 6
		views = append(views, cropper.SubImage(center))
		leftFooter := footer
		leftFooter.Max.X = bounds.Min.X + bounds.Dx()*2/3
		views = append(views, cropper.SubImage(leftFooter))
		rightFooter := footer
		rightFooter.Min.X = bounds.Min.X + bounds.Dx()/3
		views = append(views, cropper.SubImage(rightFooter))
	}
	views = append(views, img)
	reader := qrcode.NewQRCodeReader()
	hints := map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true}
	tryDecode := func(src image.Image) string {
		bitmap, err := gozxing.NewBinaryBitmapFromImage(src)
		if err != nil {
			return ""
		}
		result, err := reader.Decode(bitmap, hints)
		if err == nil {
			return receiptURL(result.GetText())
		}
		return ""
	}
	for i, view := range views {
		views[i] = resize(view, 1800)
		if link := tryDecode(views[i]); link != "" {
			return link
		}
	}
	// Thermal printers can leave thin unprinted columns through finder squares.
	// A horizontal grayscale opening bridges those gaps without changing the
	// original image. Try only after the unmodified decoding attempts.
	for _, view := range views {
		// Reuse the bounded image and grayscale pixels across all repair passes.
		bounded := grayForQR(view)
		for _, radius := range []int{1, 2, 3} {
			if link := tryDecode(repairQRColumns(bounded, radius)); link != "" {
				return link
			}
		}
		if link := tryDecode(normalizeGrayForQR(bounded)); link != "" {
			return link
		}
	}
	return ""
}

func normalizeGrayForQR(src image.Image) *image.Gray {
	out := grayForQR(src)
	var lo, hi uint8 = 255, 0
	for y := 0; y < out.Bounds().Dy(); y++ {
		for _, v := range out.Pix[y*out.Stride : y*out.Stride+out.Bounds().Dx()] {
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	if int(hi)-int(lo) < 20 {
		return out
	}
	span := int(hi) - int(lo)
	for i, v := range out.Pix {
		out.Pix[i] = uint8((int(v) - int(lo)) * 255 / span)
	}
	return out
}

func repairQRColumns(src image.Image, radius int) *image.Gray {
	gray, ok := src.(*image.Gray)
	if !ok {
		gray = grayForQR(src)
	}
	b := gray.Bounds()
	ink := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	out := image.NewGray(ink.Bounds())
	for y := 0; y < b.Dy(); y++ {
		row := gray.Pix[y*gray.Stride : y*gray.Stride+b.Dx()]
		for x := 0; x < b.Dx(); x++ {
			value := uint8(255)
			for dx := -radius; dx <= radius; dx++ {
				pixel := row[max(0, min(b.Dx()-1, x+dx))]
				value = min(value, pixel)
			}
			ink.Pix[y*ink.Stride+x] = value
		}
	}
	for y := 0; y < b.Dy(); y++ {
		row := ink.Pix[y*ink.Stride : y*ink.Stride+b.Dx()]
		for x := 0; x < b.Dx(); x++ {
			var value uint8
			for dx := -radius; dx <= radius; dx++ {
				value = max(value, row[max(0, min(b.Dx()-1, x+dx))])
			}
			out.Pix[y*out.Stride+x] = value
		}
	}
	return out
}

func grayForQR(src image.Image) *image.Gray {
	b := src.Bounds()
	out := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.Pix[y*out.Stride+x] = color.GrayModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)).(color.Gray).Y
		}
	}
	return out
}

func receiptURL(raw string) string {
	if strings.ContainsRune(raw, '\\') || strings.ContainsFunc(raw, unicode.IsControl) {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Opaque != "" {
		return ""
	}
	return u.String()
}
