package decoder

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestMakePreviewSizeAndAntialiasing(t *testing.T) {
	// 1px black/white checkerboard: point sampling aliases to pure black or white, while a proper
	// antialiased downscale averages it to mid-gray everywhere.
	const sw, sh = 2048, 1024
	src := image.NewNRGBA(image.Rect(0, 0, sw, sh))
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			v := uint8(0)
			if (x+y)%2 == 0 {
				v = 255
			}
			src.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	p := MakePreview(src, PreviewMaxSide)
	if p == nil || p.Bounds().Dx() != 512 || p.Bounds().Dy() != 256 {
		t.Fatalf("expected 512x256 preview, got %v", p.Bounds())
	}
	for _, pt := range [][2]int{{0, 0}, {100, 50}, {511, 255}, {256, 128}} {
		c := p.NRGBAAt(pt[0], pt[1])
		if c.R < 100 || c.R > 155 || c.A != 255 {
			t.Fatalf("expected antialiased mid-gray at %v, got %+v", pt, c)
		}
	}

	// Small images are kept at native size; portrait limits the height.
	if q := MakePreview(image.NewNRGBA(image.Rect(0, 0, 300, 200)), PreviewMaxSide); q.Bounds().Dx() != 300 || q.Bounds().Dy() != 200 {
		t.Fatalf("expected small image kept at 300x200, got %v", q.Bounds())
	}
	if q := MakePreview(image.NewNRGBA(image.Rect(0, 0, 1000, 4000)), PreviewMaxSide); q.Bounds().Dx() != 128 || q.Bounds().Dy() != 512 {
		t.Fatalf("expected portrait 128x512, got %v", q.Bounds())
	}

	// Transparent pixels never bleed black into opaque neighbors (premultiplied averaging).
	half := image.NewNRGBA(image.Rect(0, 0, 1024, 1024))
	for y := 0; y < 1024; y++ {
		for x := 0; x < 1024; x++ {
			if x%2 == 0 {
				half.SetNRGBA(x, y, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
			}
		}
	}
	c := MakePreview(half, PreviewMaxSide).NRGBAAt(10, 10)
	if c.R < 250 || c.A < 100 || c.A > 155 {
		t.Fatalf("expected pure red at ~50%% alpha, got %+v", c)
	}

	// YCbCr fast path (JPEG) yields the right color.
	ycc := image.NewYCbCr(image.Rect(0, 0, 1200, 800), image.YCbCrSubsampleRatio420)
	yy, cb, cr := color.RGBToYCbCr(30, 140, 220)
	for i := range ycc.Y {
		ycc.Y[i] = yy
	}
	for i := range ycc.Cb {
		ycc.Cb[i], ycc.Cr[i] = cb, cr
	}
	c = MakePreview(ycc, PreviewMaxSide).NRGBAAt(200, 100)
	if d := int(c.B) - 220; d > 3 || d < -3 || c.A != 255 {
		t.Fatalf("expected YCbCr preview ~(30,140,220), got %+v", c)
	}
}

func TestMakePreviewRGBAParity(t *testing.T) {
	rect := image.Rect(-5, 7, 30, 32)
	stride := 4*rect.Dx() + 3 // Unaligned rows, with no padding after the final pixel.
	src := &image.RGBA{Rect: rect, Stride: stride, Pix: make([]byte, stride*rect.Dy()-3)}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			var c color.RGBA
			switch {
			case x < 0:
				continue // Fully transparent.
			case x < 5:
				c = color.RGBA{255, 255, 255, 255} // All four sums reach 4080 at k=4.
			case x < 10:
				c = color.RGBA{uint8(x), uint8(y), uint8(2*x + y), 255}
			default:
				c = color.RGBA{uint8(x), uint8(y), uint8(x + y), uint8(2 * (x + y))}
			}
			src.SetRGBA(x, y, c)
		}
	}

	for _, tc := range []struct{ w, h, k int }{{35, 25, 1}, {20, 14, 2}, {13, 9, 3}, {7, 5, 4}} {
		got := MakePreview(src, tc.w)
		if got.Rect != image.Rect(0, 0, tc.w, tc.h) {
			t.Fatalf("k=%d: got bounds %v", tc.k, got.Rect)
		}
		// Compute subpixel centers directly, independent of the row and column offsets.
		center := func(pos, i, size, out int) int {
			return (2*(pos*tc.k+i) + 1) * size / (2 * tc.k * out)
		}
		for y := range tc.h {
			for x := range tc.w {
				var r, g, b, a float64
				for j := range tc.k {
					sy := rect.Min.Y + center(y, j, rect.Dy(), tc.h)
					for i := range tc.k {
						sx := rect.Min.X + center(x, i, rect.Dx(), tc.w)
						p := src.RGBAAt(sx, sy)
						r += float64(p.R)
						g += float64(p.G)
						b += float64(p.B)
						a += float64(p.A)
					}
				}
				var want color.NRGBA
				if a > 0 {
					want = color.NRGBA{
						R: uint8(math.Round(r * 255 / a)),
						G: uint8(math.Round(g * 255 / a)),
						B: uint8(math.Round(b * 255 / a)),
						A: uint8(math.Round(a / float64(tc.k*tc.k))),
					}
				}
				if pixel := got.NRGBAAt(x, y); pixel != want {
					t.Fatalf("k=%d pixel (%d,%d): got %v, want %v", tc.k, x, y, pixel, want)
				}
			}
		}
	}
}

func BenchmarkMakePreview24MP(b *testing.B) {
	src := image.NewYCbCr(image.Rect(0, 0, 6000, 4000), image.YCbCrSubsampleRatio420)
	for i := range src.Y {
		src.Y[i] = uint8(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MakePreview(src, PreviewMaxSide)
	}
}
