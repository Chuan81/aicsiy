package decoder

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestReadFitProxyFilePrefetch(t *testing.T) {
	// Only the headers need to describe large images.
	pngHead := func(w, h uint32) []byte {
		b := buildTestBombPNG(w, h, false)
		b[24] = 8 // SDR
		binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29]))
		return b
	}
	jpg := makeSmallJPEG(t, 8, 8, color.NRGBA{})
	sof := bytes.Index(jpg, []byte{0xff, 0xc0})
	if sof < 0 {
		t.Fatal("missing JPEG frame header")
	}
	binary.BigEndian.PutUint16(jpg[sof+5:], 2000)
	binary.BigEndian.PutUint16(jpg[sof+7:], 3000)
	jpg = injectJPEGSegment(jpg, 0xfe, make([]byte, 512))

	dib := make([]byte, 40)
	binary.LittleEndian.PutUint32(dib, 40)
	binary.LittleEndian.PutUint32(dib[4:], 2400)
	binary.LittleEndian.PutUint32(dib[8:], 2000)
	dib[12], dib[14] = 1, 24
	webp := make([]byte, 30)
	copy(webp, "RIFF\x16\x00\x00\x00WEBPVP8X\x0a")
	binary.LittleEndian.PutUint16(webp[24:], 2400-1)
	binary.LittleEndian.PutUint16(webp[27:], 2000-1)

	dir := t.TempDir()
	for _, tc := range []struct {
		name string
		head []byte
		side int
		skip bool
	}{
		{"pixel-limit.png", pngHead(3000, 1500), 3000, false},
		{"side-limit.png", pngHead(3000, 1501), 3000, true},
		{"panorama.png", pngHead(6000, 1500), 2044, true}, // scaled height 511
		{"proxy.png", pngHead(6000, 1500), 2048, false},   // scaled height 512
		{"side-limit.bmp", wrapHeaderlessDIB(dib), 2400, true},
		{"side-limit.dib", dib, 2400, true},
		{"side-limit.webp", webp, 2400, true},
		{"within-probe.jpg", jpg, 3000, true},
		{"proxy.jpg", jpg, 1600, false},
		{"past-probe.jpg", injectJPEGSegment(jpg, 0xfe, make([]byte, 4096)), 3000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, max(4096, len(tc.head))+1)
			copy(data, tc.head)
			data[len(data)-1] = 0xa5
			path := filepath.Join(dir, tc.name)
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			size := int64(len(data))
			if tc.skip {
				size++ // Reading the entire advertised payload would fail with a short read.
			}
			got, err := readFitProxyFile(t.Context(), path, size, tc.side, true)
			if err != nil {
				t.Fatal(err)
			}
			if tc.skip && got != nil {
				t.Fatalf("read %d bytes, want early rejection", len(got))
			}
			if !tc.skip && !bytes.Equal(got, data) {
				t.Fatal("expected the complete original file")
			}
		})
	}

	t.Run("unsafe.png", func(t *testing.T) {
		path := filepath.Join(dir, "unsafe.png")
		if err := os.WriteFile(path, pngHead(40000, 40000), 0o600); err != nil {
			t.Fatal(err)
		}
		want := checkDecodeDimensions(image.Config{Width: 40000, Height: 40000})
		if a, err := DecodeForPrefetch(t.Context(), path, 1600); a != nil || err == nil || err.Error() != want.Error() {
			t.Fatalf("got %v, %v, want dimension error %v", a, err, want)
		}
	})
}

func TestDecodeForPrefetchSmallMatchesDisplay(t *testing.T) {
	for _, name := range []string{"04_headerless_32bpp.dib", "05_exif_orient6_p3.jpeg", "15_alpha_transparent.png", "16_alpha_transparent.webp"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("..", "..", "testdata", "compat", name)
			got, err := DecodeForPrefetch(t.Context(), path, 1600)
			if err != nil || got == nil {
				t.Fatalf("prefetch returned %v, %v", got, err)
			}
			defer got.Close()
			want, err := DecodeForDisplay(t.Context(), path, 1600)
			if err != nil {
				t.Fatal(err)
			}
			defer want.Close()
			if got.IsFitProxy() || got.PreviewOnly || got.Path != path || got.FileSize != want.FileSize ||
				got.SourceModified.IsZero() || !got.SourceModified.Equal(want.SourceModified) {
				t.Fatal("small image should retain full asset and source metadata")
			}
			if got.Width != want.Width || got.Height != want.Height || got.Format != want.Format ||
				got.HasAlpha != want.HasAlpha || got.ColorProfile != want.ColorProfile ||
				!bytes.Equal(got.base.Pix, want.base.Pix) || !bytes.Equal(got.Thumb.Pix, want.Thumb.Pix) {
				t.Fatal("prefetched pixels or metadata differ from display")
			}
		})
	}
}

func TestDecodeForPrefetchLargeJPEG(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "samples", "01_polar_lights_5k.jpg")
	for _, side := range []int{0, 6000, 256} {
		if a, err := DecodeForPrefetch(t.Context(), path, side); a != nil || err != nil {
			t.Fatalf("ineligible side %d returned %v, %v", side, a, err)
		}
	}
	a, err := DecodeForPrefetch(t.Context(), path, 1600)
	if runtime.GOOS != "windows" {
		if a != nil || err != nil {
			t.Fatalf("without native scaling got %v, %v", a, err)
		}
		return
	}
	if err != nil || a == nil {
		t.Fatalf("large JPEG returned %v, %v", a, err)
	}
	defer a.Close()
	w, h := a.Bitmap.Size()
	if !a.IsFitProxy() || a.PreviewOnly || max(w, h) != 1600 || a.Width != 5278 || a.Height != 3519 ||
		a.SourceModified.IsZero() || a.Preview == nil || a.Thumb == nil {
		t.Fatalf("unexpected JPEG proxy %dx%d for %dx%d", w, h, a.Width, a.Height)
	}
}

func TestDecodeForPrefetchSkipsFullRasterFallback(t *testing.T) {
	// WIC declines 1-bit PNG. The ordinary fit decoder can still make a proxy
	// by decoding every pixel and then downsampling in Go.
	var buf bytes.Buffer
	src := image.NewPaletted(image.Rect(0, 0, 2400, 2000), color.Palette{color.Black, color.White})
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "palette.png")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if a, err := DecodeForPrefetch(t.Context(), path, 1024); a != nil || err != nil {
		t.Fatalf("speculative decode returned %v, %v", a, err)
	}
	a, err := DecodeForDisplay(t.Context(), path, 1024)
	if err != nil || !a.IsFitProxy() {
		t.Fatalf("display lost its raster fallback: %v, %v", a, err)
	}
	a.Close()
}

func TestDecodeForPrefetchSkipsHeavyInputs(t *testing.T) {
	t.Setenv("AICSIY_RAW_DLL", "off")
	dir := filepath.Join("..", "..", "testdata")
	jpeg := makeSmallJPEG(t, 64, 48, color.NRGBA{R: 255, A: 255})
	hdr := filepath.Join(t.TempDir(), "gainmap.jpg")
	if err := os.WriteFile(hdr, buildUltraHDRJPEGWithMPF(t, jpeg, jpeg), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		hdr,
		filepath.Join(dir, "compat", "01_layered_rgba.psd"),
		filepath.Join(dir, "compat", "07_cmyk_icc.jpe"),
		filepath.Join(dir, "compat", "08_multipage_16bit.tiff"),
		filepath.Join(dir, "compat", "11_animated_vp8x.webp"),
		filepath.Join(dir, "compat", "13_hdr_pq_16bit.png"),
		filepath.Join(dir, "compat", "14_tall_webtoon_tile.png"),
		filepath.Join(dir, "compat", "17_exr_preview.exr"),
		filepath.Join(dir, "samples", "08_pluto_rotation_nasa.apng"),
		filepath.Join(dir, "samples", "12_forest_clearing_aerial.jxl"),
		filepath.Join(dir, "samples", "20_canon_eos_1000d.cr2"),
		"photos.zip|image.jpg",
	} {
		if a, err := DecodeForPrefetch(t.Context(), path, 1600); a != nil || err != nil {
			t.Errorf("%s returned %v, %v", path, a, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if a, err := DecodeForPrefetch(ctx, hdr, 1600); a != nil || err != context.Canceled {
		t.Fatalf("canceled prefetch returned %v, %v", a, err)
	}
}

func TestDecodeForPrefetchRAW(t *testing.T) {
	if !HasFastRAWBackend() {
		t.Skip("fast RAW backend unavailable")
	}
	if be := loadFastRAWBackend(); be.openFileV2 == nil && be.openFileV4 == nil {
		t.Skip("RAW backend requires the full file in memory")
	}
	path := filepath.Join("..", "..", "testdata", "samples", "20_canon_eos_1000d.cr2")
	a, err := DecodeForPrefetch(t.Context(), path, 1600)
	if err != nil || a == nil {
		t.Fatalf("RAW prefetch returned %v, %v", a, err)
	}
	defer a.Close()
	w, h := a.Bitmap.Size()
	if a.Format != FormatRAW || !a.IsFitProxy() || a.PreviewOnly || w >= a.Width || h >= a.Height || a.SourceModified.IsZero() {
		t.Fatalf("unexpected RAW proxy %dx%d for %dx%d", w, h, a.Width, a.Height)
	}
}
