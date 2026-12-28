package ui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"

	"aicsiy/internal/app"

	myui "github.com/egoist/mygo/ui"
)

func TestGalleryThumbnailRequestsFollowViewport(t *testing.T) {
	dir := t.TempDir()
	for i := range galleryPageSize {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%03d.jpg", i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, low := range []bool{false, true} {
		t.Run(fmt.Sprintf("low=%t", low), func(t *testing.T) {
			st := app.NewState(&fakeHost{})
			t.Cleanup(st.Cache.Clear)
			st.Playlist.OpenList([]string{dir})
			st.Settings.LowResourceMode = low
			st.GalleryOpen = true
			a := NewAppUI(st)
			t.Cleanup(a.releaseWave2BState)
			ts := a.thumbStore
			t.Cleanup(ts.Clear)
			// Hold all requests in the local queue so Len counts exactly the
			// thumbnails the gallery requested and has yet to cancel.
			ts.SkipBackground = nil
			ts.SetForegroundBusy(true)
			tt := myui.NewTester(a.buildGalleryOverlay, 1200, 780)
			tt.Frame()
			want := 6 * 6 // five visible rows plus one row of overscan
			if low {
				want = 6 * 5
			}
			if got := ts.Len(); got != want {
				t.Fatalf("initial requests = %d, want %d", got, want)
			}
			a.galleryScroll.Y = 1500
			tt.Frame()
			if got := ts.Len(); got > 1 {
				t.Fatalf("fast scroll left %d requests for disjoint windows", got)
			}
			tt.Advance(galleryThumbSettle)
			if ts.Len() < 6*5 {
				t.Fatal("visible rows did not resume automatically after scrolling")
			}
			a.galleryQuery = "missing"
			tt.Frame()
			if got := ts.Len(); got != 0 {
				t.Fatalf("empty filter left %d stale requests", got)
			}
			a.galleryScroll.Y = 0
			a.galleryQuery = ""
			a.setGalleryDensity(galleryDensityCompact)
			tt.SetSize(2050, 1200)
			tt.Frame()
			if got := ts.Len(); got != galleryPageSize {
				t.Fatalf("large viewport retained %d of %d visible thumbnails", got, galleryPageSize)
			}
			if low {
				// Fill the cache so canceling pending work alone cannot shrink it.
				img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
				for i := range galleryPageSize {
					ts.Seed(st.Playlist.At(i), img)
				}
				tt.SetSize(1200, 780)
				tt.Frame()
				if ts.Len() != thumbCapGalleryLow || a.lastThumbCap != thumbCapGalleryLow {
					t.Fatalf("after resize cache=%d base cap=%d", ts.Len(), a.lastThumbCap)
				}
			}
		})
	}
}
