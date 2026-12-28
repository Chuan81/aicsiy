//go:build windows

package decoder

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"testing"

	"golang.org/x/image/tiff"
)

func TestExpandWIC24RowsParity(t *testing.T) {
	for _, bgr := range []bool{false, true} {
		for _, w := range []int{1, 2, 3, 4, 5, 7, 8, 13, 19, 32} {
			const h = 2
			stride := w*4 + 3
			pix := make([]byte, stride*h)
			orig := make([]byte, stride*h)
			for y := range h {
				for x := range w {
					si := y*stride + x*3
					pix[si+0] = byte((1 + y*37 + x*7) & 255)
					pix[si+1] = byte((2 + y*53 + x*11) & 255)
					pix[si+2] = byte((3 + y*71 + x*13) & 255)
				}
				pix[y*stride+w*4] = 99
				pix[y*stride+w*4+1] = 88
				pix[y*stride+w*4+2] = 77
			}
			copy(orig, pix)
			expandWIC24Rows(pix, w, h, stride, bgr)
			for y := range h {
				for x := range w {
					si := y*stride + x*3
					di := y*stride + x*4
					r, g, b := orig[si+0], orig[si+1], orig[si+2]
					if bgr {
						r, b = b, r
					}
					if pix[di] != r || pix[di+1] != g || pix[di+2] != b || pix[di+3] != 255 {
						t.Fatalf("BGR=%t w=%d (%d,%d): got %v, want [%d %d %d 255]", bgr, w, x, y, pix[di:di+4], r, g, b)
					}
				}
				if pix[y*stride+w*4] != 99 || pix[y*stride+w*4+1] != 88 || pix[y*stride+w*4+2] != 77 {
					t.Fatalf("BGR=%t w=%d row %d: clobbered padding %v", bgr, w, y, pix[y*stride+w*4:y*stride+stride])
				}
			}
		}
	}
}

func TestUnpack24StripParity(t *testing.T) {
	for _, bgr := range []bool{false, true} {
		// Width 7 exercises both the 4-pixel-unrolled loop and the 3-pixel tail across 2 padded rows.
		const w, h = 7, 2
		srcStride := (w*3 + 3) &^ 3
		dstStride := w*4 + 3
		src := make([]byte, srcStride*h)
		dst := make([]byte, dstStride*h)
		for y := range h {
			for x := range w {
				si := y*srcStride + x*3
				src[si+0] = byte(1 + y*30 + x*3)
				src[si+1] = byte(2 + y*30 + x*3)
				src[si+2] = byte(3 + y*30 + x*3)
			}
			// Sentinel bytes in destination row padding must stay untouched.
			dst[y*dstStride+w*4] = 99
			dst[y*dstStride+w*4+1] = 88
			dst[y*dstStride+w*4+2] = 77
		}
		unpack24Strip(src, dst, w, h, srcStride, dstStride, bgr)
		for y := range h {
			for x := range w {
				si := y*srcStride + x*3
				di := y*dstStride + x*4
				r, g, b := src[si+0], src[si+1], src[si+2]
				if bgr {
					r, b = b, r
				}
				if dst[di] != r || dst[di+1] != g || dst[di+2] != b || dst[di+3] != 255 {
					t.Fatalf("BGR=%t (%d,%d): got %v, want [%d %d %d 255]", bgr, x, y, dst[di:di+4], r, g, b)
				}
			}
			if dst[y*dstStride+w*4] != 99 || dst[y*dstStride+w*4+1] != 88 || dst[y*dstStride+w*4+2] != 77 {
				t.Fatalf("BGR=%t row %d: clobbered padding %v", bgr, y, dst[y*dstStride+w*4:y*dstStride+dstStride])
			}
		}
	}
}

func TestFastIntMathExactParity(t *testing.T) {
	for k := 1; k <= 4; k++ {
		n := uint32(k * k)
		for s := uint32(0); s <= n*255; s++ {
			if got, want := divSamplesU32(s, k), (s+n/2)/n; got != want {
				t.Fatalf("divSamplesU32(%d, %d) = %d, want %d", s, k, got, want)
			}
		}
	}
	for x := uint32(0); x <= 65535; x++ {
		if got, want := div255Exact(x), x/255; got != want {
			t.Fatalf("div255Exact(%d) = %d, want %d", x, got, want)
		}
	}
	for _, x := range []uint32{0, 1, 254, 255, 256, 65152, 16383*255 + 127, 1<<24 - 1} {
		if got, want := div255Wide(x), x/255; got != want {
			t.Fatalf("div255Wide(%d) = %d, want %d", x, got, want)
		}
	}
	for a := uint32(1); a < 256; a++ {
		m := invAlphaMul32[a]
		halfA := a >> 1
		for c := uint32(0); c <= a; c++ {
			num := c*255 + halfA
			if got, want := uint32((uint64(num)*m)>>32), num/a; got != want {
				t.Fatalf("invAlphaMul32 premul a=%d c=%d: got %d, want %d", a, c, got, want)
			}
		}
		for lv := uint32(0); lv <= 16383; lv += 3 {
			num := lv*255 + halfA
			if num >= 16384*a-1 {
				break
			}
			if got, want := uint32((uint64(num)*m)>>32), num/a; got != want {
				t.Fatalf("invAlphaMul32 lin a=%d lv=%d: got %d, want %d", a, lv, got, want)
			}
		}
	}
	lut := getAlphaPremulLin14()
	for a := uint32(0); a < 256; a++ {
		for c := uint32(0); c < 256; c++ {
			var want uint16
			if a == 255 {
				want = srgbToLin14[c]
			} else if a > 0 {
				sr := (min(c, a)*255 + a/2) / a
				if sr > 255 {
					sr = 255
				}
				want = uint16((uint32(srgbToLin14[sr])*a + 127) / 255)
			}
			if got := lut[(a<<8)+c]; got != want {
				t.Fatalf("alphaPremulLin14[a=%d,c=%d] = %d, want %d", a, c, got, want)
			}
		}
	}
}

func TestWICJPEGFitProxyStrips(t *testing.T) {
	data, err := os.ReadFile("../../testdata/samples/01_polar_lights_5k.jpg")
	if err != nil {
		t.Fatal(err)
	}
	// Odd width exercises row padding and the last partial strip. The direct
	// thumbnail path uses the same Fant scaler with the WIC format converter.
	const side = 1281
	var reference *image.RGBA
	withWICFrame(data, func(factory, frame uintptr) {
		reference = scaleWICThumbnailDirect(factory, frame, 5278, 3519, side)
	})
	if reference == nil || reference.Bounds().Dx() != side {
		t.Fatal("failed to scale reference JPEG")
	}
	for orientation := 1; orientation <= 8; orientation++ {
		got, alpha, channels, _, _, _ := decodeFastNativeFitProxyOriented(t.Context(), data, FormatJPEG, orientation, side)
		want := orientToRGBA(reference, orientation)
		if got == nil || alpha || channels != 3 || got.Rect != want.Rect || !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("scaled JPEG differs from WIC conversion for orientation %d", orientation)
		}
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, _, _, _, _, _ := decodeFastNativeFitProxyOriented(ctx, data, FormatJPEG, 1, side); got != nil {
		t.Fatal("canceled WIC job returned an image")
	}
}

func TestWICFlipRotatorParityAll8Orientations(t *testing.T) {
	// Asymmetric non-square pattern with unique corner & gradient colors so any transpose/flip error fails immediately.
	const w, h = 48, 32
	src := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r := uint8(x * 5)
			g := uint8(y * 7)
			b := uint8((x*3 + y*11) & 255)
			src.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	// Distinct 4x4 corner blocks.
	fillCorner := func(x0, y0 int, c color.RGBA) {
		for dy := 0; dy < 4; dy++ {
			for dx := 0; dx < 4; dx++ {
				src.SetRGBA(x0+dx, y0+dy, c)
			}
		}
	}
	fillCorner(0, 0, color.RGBA{255, 0, 0, 255})
	fillCorner(w-4, 0, color.RGBA{0, 255, 0, 255})
	fillCorner(0, h-4, color.RGBA{0, 0, 255, 255})
	fillCorner(w-4, h-4, color.RGBA{255, 255, 0, 255})

	// 1. Lossless PNG with semi-transparent alpha (32bpp WIC path): must be 100% bit-exact for all 8 orientations!
	srcAlpha := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src.RGBAAt(x, y)
			a := uint8(255)
			if (x+y)%5 == 0 {
				a = uint8(64 + (x*3+y*5)%190)
			} else if x == 1 && y == 1 {
				a = 0
			}
			srcAlpha.SetNRGBA(x, y, color.NRGBA{R: c.R, G: c.G, B: c.B, A: a})
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, srcAlpha); err != nil {
		t.Fatal(err)
	}
	pngData := pngBuf.Bytes()

	for o := 1; o <= 8; o++ {
		got, _, _, origW, origH, oriented := decodeFastNativeRGBACappedOriented(t.Context(), pngData, FormatPNG, o)
		if got == nil {
			t.Fatalf("PNG WIC decode returned nil for orientation %d", o)
		}
		if o > 1 && !oriented {
			t.Fatalf("PNG orientation %d was not fused by WIC oriented strip path", o)
		}
		want := orientToRGBA(srcAlpha, o)
		if origW != want.Rect.Dx() || origH != want.Rect.Dy() {
			t.Fatalf("PNG o=%d origDims=%dx%d want %dx%d", o, origW, origH, want.Rect.Dx(), want.Rect.Dy())
		}
		if got.Rect != want.Rect {
			t.Fatalf("PNG o=%d rect=%v want %v", o, got.Rect, want.Rect)
		}
		for y := 0; y < want.Rect.Dy(); y++ {
			for x := 0; x < want.Rect.Dx(); x++ {
				if gpx, wpx := got.RGBAAt(x, y), want.RGBAAt(x, y); gpx != wpx {
					t.Fatalf("PNG32 WIC orient mismatch o=%d at (%d,%d): got %+v want %+v", o, x, y, gpx, wpx)
				}
			}
		}
	}

	// 2. JPEG (24bppBGR strip WIC path): compare WIC-rotated against WIC-unrotated + orientToRGBA.
	var jpgBuf bytes.Buffer
	if err := jpeg.Encode(&jpgBuf, src, &jpeg.Options{Quality: 98}); err != nil {
		t.Fatal(err)
	}
	jpgData := jpgBuf.Bytes()
	baseJPG, _, _, _, _, _ := decodeFastNativeRGBACappedOriented(t.Context(), jpgData, FormatJPEG, 1)
	if baseJPG == nil {
		t.Fatal("JPEG baseline WIC decode returned nil")
	}
	for o := 2; o <= 8; o++ {
		got, _, _, origW, origH, oriented := decodeFastNativeRGBACappedOriented(t.Context(), jpgData, FormatJPEG, o)
		if got == nil || !oriented {
			t.Fatalf("JPEG WIC orientation %d failed: got=%v oriented=%v", o, got != nil, oriented)
		}
		want := orientToRGBA(baseJPG, o)
		if origW != want.Rect.Dx() || origH != want.Rect.Dy() || got.Rect != want.Rect {
			t.Fatalf("JPEG o=%d dims mismatch: got=%v orig=%dx%d want=%v", o, got.Rect, origW, origH, want.Rect)
		}
		for y := 0; y < want.Rect.Dy(); y++ {
			for x := 0; x < want.Rect.Dx(); x++ {
				if gpx, wpx := got.RGBAAt(x, y), want.RGBAAt(x, y); gpx != wpx {
					t.Fatalf("JPEG WIC FlipRotator mismatch o=%d at (%d,%d): got %+v want %+v", o, x, y, gpx, wpx)
				}
			}
		}
	}

	// 3. TIFF page WIC FlipRotator parity.
	var tifBuf bytes.Buffer
	if err := tiff.Encode(&tifBuf, src, nil); err != nil {
		t.Fatal(err)
	}
	tifData := tifBuf.Bytes()
	for o := 2; o <= 8; o++ {
		got, _, _, _, origW, origH, oriented := decodeFastNativePageRGBAOriented(tifData, 0, o)
		if got == nil || !oriented {
			t.Fatalf("TIFF WIC orientation %d failed: got=%v oriented=%v", o, got != nil, oriented)
		}
		want := orientToRGBA(src, o)
		if origW != want.Rect.Dx() || origH != want.Rect.Dy() || got.Rect != want.Rect {
			t.Fatalf("TIFF o=%d dims mismatch", o)
		}
		for y := 0; y < want.Rect.Dy(); y++ {
			for x := 0; x < want.Rect.Dx(); x++ {
				if gpx, wpx := got.RGBAAt(x, y), want.RGBAAt(x, y); gpx != wpx {
					t.Fatalf("TIFF WIC FlipRotator mismatch o=%d at (%d,%d): got %+v want %+v", o, x, y, gpx, wpx)
				}
			}
		}
	}

	// 4. Multi-strip non-multiple-of-32 JPEG (611x541 > 256 stripRows) verifying exact strip + tile boundary parity!
	const mw, mh = 611, 541
	big := image.NewRGBA(image.Rect(0, 0, mw, mh))
	for y := 0; y < mh; y++ {
		for x := 0; x < mw; x++ {
			big.SetRGBA(x, y, color.RGBA{
				R: uint8((x*7 + y*3) & 255),
				G: uint8((x*11 + y*5) & 255),
				B: uint8((x*13 + y*17) & 255),
				A: 255,
			})
		}
	}
	var bigJpg bytes.Buffer
	if err := jpeg.Encode(&bigJpg, big, &jpeg.Options{Quality: 92}); err != nil {
		t.Fatal(err)
	}
	bigJpgData := bigJpg.Bytes()
	baseBig, _, _, _, _, _ := decodeFastNativeRGBACappedOriented(t.Context(), bigJpgData, FormatJPEG, 1)
	if baseBig == nil {
		t.Fatal("multi-strip JPEG baseline decode returned nil")
	}
	for o := 2; o <= 8; o++ {
		got, _, _, origW, origH, oriented := decodeFastNativeRGBACappedOriented(t.Context(), bigJpgData, FormatJPEG, o)
		if got == nil || !oriented {
			t.Fatalf("multi-strip JPEG o=%d failed: got=%v oriented=%v", o, got != nil, oriented)
		}
		want := orientToRGBA(baseBig, o)
		if origW != want.Rect.Dx() || origH != want.Rect.Dy() || got.Rect != want.Rect {
			t.Fatalf("multi-strip JPEG o=%d dims mismatch: got=%v orig=%dx%d want=%v", o, got.Rect, origW, origH, want.Rect)
		}
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("multi-strip JPEG o=%d pixel mismatch vs orientToRGBA", o)
		}
	}

	// 5. Grayscale JPEG (8bppGray -> IWICFormatConverter -> copyWIC32StripsOriented path).
	graySrc := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			graySrc.SetGray(x, y, color.Gray{Y: uint8((x*5 + y*11) & 255)})
		}
	}
	var grayBuf bytes.Buffer
	if err := jpeg.Encode(&grayBuf, graySrc, &jpeg.Options{Quality: 98}); err != nil {
		t.Fatal(err)
	}
	grayData := grayBuf.Bytes()
	baseGray, _, _, _, _, _ := decodeFastNativeRGBACappedOriented(t.Context(), grayData, FormatJPEG, 1)
	if baseGray == nil {
		t.Fatal("Grayscale JPEG baseline decode returned nil")
	}
	for o := 2; o <= 8; o++ {
		got, _, _, origW, origH, oriented := decodeFastNativeRGBACappedOriented(t.Context(), grayData, FormatJPEG, o)
		if got == nil || !oriented {
			t.Fatalf("Grayscale JPEG o=%d failed: got=%v oriented=%v", o, got != nil, oriented)
		}
		want := orientToRGBA(baseGray, o)
		if origW != want.Rect.Dx() || origH != want.Rect.Dy() || got.Rect != want.Rect {
			t.Fatalf("Grayscale JPEG o=%d dims mismatch", o)
		}
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("Grayscale JPEG o=%d pixel mismatch vs orientToRGBA", o)
		}
	}
}

func BenchmarkWICOrientDecode(b *testing.B) {
	// 24MP (6000x4000) RGB JPEG, 12MP (4000x3000) Grayscale JPEG, 12MP 32bpp PNG, 12MP TIFF.
	makeGradRGBA := func(w, h int) *image.RGBA {
		im := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			row := im.Pix[y*im.Stride : y*im.Stride+w*4]
			for x := 0; x < w; x++ {
				o := x * 4
				row[o+0] = byte((x + y) & 255)
				row[o+1] = byte((x*3 + y) & 255)
				row[o+2] = byte((x + y*5) & 255)
				row[o+3] = 255
			}
		}
		return im
	}
	makeGradGray := func(w, h int) *image.Gray {
		im := image.NewGray(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			row := im.Pix[y*im.Stride : y*im.Stride+w]
			for x := 0; x < w; x++ {
				row[x] = byte((x*3 + y*5) & 255)
			}
		}
		return im
	}

	var jpg24 bytes.Buffer
	if err := jpeg.Encode(&jpg24, makeGradRGBA(6000, 4000), &jpeg.Options{Quality: 90}); err != nil {
		b.Fatal(err)
	}
	jpg24Bytes := jpg24.Bytes()

	var gray12 bytes.Buffer
	if err := jpeg.Encode(&gray12, makeGradGray(4000, 3000), &jpeg.Options{Quality: 90}); err != nil {
		b.Fatal(err)
	}
	gray12Bytes := gray12.Bytes()

	im12 := makeGradRGBA(4000, 3000)
	im12Alpha := image.NewNRGBA(image.Rect(0, 0, 4000, 3000))
	for y := 0; y < 3000; y++ {
		srow := im12.Pix[y*im12.Stride : y*im12.Stride+4000*4]
		drow := im12Alpha.Pix[y*im12Alpha.Stride : y*im12Alpha.Stride+4000*4]
		copy(drow, srow)
		drow[3] = 200
	}
	var png12 bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&png12, im12Alpha); err != nil {
		b.Fatal(err)
	}
	png12Bytes := png12.Bytes()

	var tif12 bytes.Buffer
	if err := tiff.Encode(&tif12, im12, nil); err != nil {
		b.Fatal(err)
	}
	tif12Bytes := tif12.Bytes()

	for _, tc := range []struct {
		name   string
		data   []byte
		format Format
		orient int
		page   bool
	}{
		{"JPEG24MP_o1", jpg24Bytes, FormatJPEG, 1, false},
		{"JPEG24MP_o3", jpg24Bytes, FormatJPEG, 3, false},
		{"JPEG24MP_o6", jpg24Bytes, FormatJPEG, 6, false},
		{"JPEG24MP_o8", jpg24Bytes, FormatJPEG, 8, false},
		{"GrayJPEG12MP_o1", gray12Bytes, FormatJPEG, 1, false},
		{"GrayJPEG12MP_o6", gray12Bytes, FormatJPEG, 6, false},
		{"PNG12MP_o1", png12Bytes, FormatPNG, 1, false},
		{"PNG12MP_o6", png12Bytes, FormatPNG, 6, false},
		{"TIFF12MP_o1", tif12Bytes, FormatTIFF, 1, true},
		{"TIFF12MP_o6", tif12Bytes, FormatTIFF, 6, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var got *image.RGBA
				if tc.page {
					got, _, _, _, _, _, _ = decodeFastNativePageRGBAOriented(tc.data, 0, tc.orient)
				} else {
					got, _, _, _, _, _ = decodeFastNativeRGBACappedOriented(b.Context(), tc.data, tc.format, tc.orient)
				}
				if got == nil {
					b.Fatal("decode returned nil")
				}
			}
		})
	}
}
