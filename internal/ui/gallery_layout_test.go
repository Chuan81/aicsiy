package ui

import (
	"fmt"
	"image/color"
	"math"
	"path/filepath"
	"testing"

	myui "github.com/egoist/mygo/ui"
)

func abs32(v float32) float32 {
	return float32(math.Abs(float64(v)))
}

// TestGalleryColumnAlignmentIncompleteLastRowAndBorders reproduces the 28-item gallery
// grid misalignment where incomplete trailing rows (with empty placeholder cells) and
// thicker selection borders (1.5px current, 2px multi-select) caused cards to expand
// horizontally relative to full rows above them.
func TestGalleryColumnAlignmentIncompleteLastRowAndBorders(t *testing.T) {
	dir := t.TempDir()
	const total = 28
	paths := make([]string, 0, total)
	names := make([]string, 0, total)
	for i := 1; i <= total; i++ {
		name := fmt.Sprintf("%02d_item.png", i)
		p := filepath.Join(dir, name)
		writeTestPNG(t, p, 96, 64, color.RGBA{R: uint8(i * 8), G: 110, B: 160, A: 255})
		paths = append(paths, p)
		names = append(names, name)
	}

	// Open on item 3 (03_item.png, current card with 1.5px border on row 0) just like the bug report.
	_, _, ui := newWave2BApp(t, paths[2])
	ui.toggleGallery()

	assertAligned := func(t *testing.T, tt *myui.Tester, winW int, cols int, label string) {
		t.Helper()
		// Scroll to top first so row 0..3 are guaranteed rendered, then check every visible row.
		r0, ok := tt.Find(names[0])
		if !ok {
			t.Fatalf("%s: missing card %q", label, names[0])
		}
		refW := r0.W
		colX := make([]float32, cols)
		for c := 0; c < cols; c++ {
			rc, ok := tt.Find(names[c])
			if !ok {
				t.Fatalf("%s: missing row-0 col-%d card %q", label, c, names[c])
			}
			if abs32(rc.W-refW) > 0.05 {
				t.Fatalf("%s: row-0 col-%d width %.4f differs from col-0 %.4f", label, c, rc.W, refW)
			}
			colX[c] = rc.X
		}

		// Verify every visible card across all rows (including incomplete last row) shares
		// exact column X and width with row 0. Overscan rows clipped entirely outside the
		// scroll viewport report W==0/H==0 from Tester.Find and are checked after scrolling.
		for idx, name := range names {
			r, ok := tt.Find(name)
			if !ok || (r.W == 0 && r.H == 0) {
				continue
			}
			col := idx % cols
			if abs32(r.X-colX[col]) > 0.05 {
				t.Fatalf("%s: card %q (idx=%d col=%d) X=%.4f misaligned from col %d X=%.4f",
					label, name, idx, col, r.X, col, colX[col])
			}
			if abs32(r.W-refW) > 0.05 {
				t.Fatalf("%s: card %q (idx=%d col=%d) W=%.4f misaligned from row-0 W=%.4f",
					label, name, idx, col, r.W, refW)
			}
		}

		// Verify rendered coordinates also agree with galleryCardRect (marquee hit-testing).
		padX := float32(20)
		if winW < 720 {
			padX = 12
		}
		gap := float32(10)
		tileW := ui.galleryTileWidth()
		innerW := max(float32(winW)-padX*2, 240)
		if innerW < 560 {
			tileW = min(tileW, 120)
		}
		thumbH := float32(math.Round(float64(tileW * 0.70)))
		cardH := thumbH + 6 + 16 + 6*2 + 4
		g := galleryGeom{
			padX: padX, topPad: 10, gap: gap,
			cardH: cardH, rowStride: cardH + gap,
			cols: cols, startIdx: 0, count: total,
		}
		for _, idx := range []int{0, 2, cols - 1, total - 4, total - 1} {
			if idx < 0 || idx >= total {
				continue
			}
			r, ok := tt.Find(names[idx])
			if !ok || (r.W == 0 && r.H == 0) {
				continue
			}
			want := galleryCardRect(g, float32(winW), idx)
			if abs32(r.X-want.x0) > 0.05 || abs32((r.X+r.W)-want.x1) > 0.05 {
				t.Fatalf("%s: card %q rendered [%.2f..%.2f] != galleryCardRect [%.2f..%.2f]",
					label, names[idx], r.X, r.X+r.W, want.x0, want.x1)
			}
		}
	}

	// 1. Exact screenshot reproducer: 28 items in 6 columns (4 full rows + 4-card incomplete last row).
	tt := myui.NewTester(wave2bView(ui), 1216, 836)
	tt.Frame()
	tt.Frame()
	assertAligned(t, tt, 1216, 6, "6col-top")

	// Scroll to the bottom so Row 5 (25..28) is fully visible (same state as the user screenshot).
	tt.Key(0, myui.KeyEnd)
	tt.Frame()
	tt.Frame()
	if ui.galleryScroll.Y <= 0 {
		t.Fatalf("expected gallery to scroll down to reveal last row at 1216x836, got scrollY=%.1f", ui.galleryScroll.Y)
	}
	assertAligned(t, tt, 1216, 6, "6col-scrolled-bottom")

	// Multi-select a mix of cards on Row 1 and Row 5 (2px border) and verify zero horizontal drift.
	ui.gallerySetSelected(paths[0], true)
	ui.gallerySetSelected(paths[1], true)
	ui.gallerySetSelected(paths[24], true) // 25_item.png on incomplete last row
	ui.gallerySetSelected(paths[27], true) // 28_item.png on incomplete last row
	tt.Frame()
	assertAligned(t, tt, 1216, 6, "6col-multi-select")
	ui.galleryClearSelection()

	// Navigate back to top row: scrollY must return cleanly to 0 with topPad intact.
	tt.Key(0, myui.KeyHome)
	tt.Frame()
	tt.Frame()
	if ui.galleryScroll.Y != 0 {
		t.Fatalf("KeyHome expected scrollY=0, got %.2f", ui.galleryScroll.Y)
	}
	r0, ok := tt.Find(names[0])
	if !ok || abs32(r0.Y-(topBarHeight+10)) > 0.05 {
		t.Fatalf("row-0 top expected %.1f, got %+v (ok=%v)", topBarHeight+10, r0, ok)
	}

	// 2. Resize across multiple column counts & densities (including 1-card and 5-card incomplete last rows).
	cases := []struct {
		w, h    int
		density galleryDensity
		cols    int
		name    string
	}{
		{1200, 825, galleryDensityStandard, 6, "standard-6col-4rem"},
		{1040, 860, galleryDensityStandard, 5, "standard-5col-3rem"},
		{860, 900, galleryDensityStandard, 4, "standard-4col-full"},
		{1200, 860, galleryDensityCompact, 9, "compact-9col-1rem"},
		{1200, 860, galleryDensityLarge, 4, "large-4col"},
		{1280, 900, galleryDensityLarge, 5, "large-5col-3rem"},
	}
	for _, tc := range cases {
		ui.setGalleryDensity(tc.density)
		ui.gallerySelected = 0
		ui.galleryScroll = myui.ScrollState{}
		ui.galleryScrollGen++
		ui.galleryScrollNeed = true
		tt.SetSize(tc.w, tc.h)
		tt.Frame()
		tt.Frame()
		assertAligned(t, tt, tc.w, tc.cols, tc.name+"-top")

		// Scroll to bottom so the incomplete last row is visible and explicitly verified.
		rTop0, _ := tt.Find(names[0])
		colX := make([]float32, tc.cols)
		for c := 0; c < tc.cols; c++ {
			rc, _ := tt.Find(names[c])
			colX[c] = rc.X
		}
		tt.Key(0, myui.KeyEnd)
		tt.Frame()
		tt.Frame()
		lastRowStart := ((total - 1) / tc.cols) * tc.cols
		for idx := lastRowStart; idx < total; idx++ {
			r, ok := tt.Find(names[idx])
			if !ok || r.W <= 0 || r.H <= 0 {
				t.Fatalf("%s-bottom: expected last-row card %q visible, got ok=%v rect=%+v", tc.name, names[idx], ok, r)
			}
			col := idx % tc.cols
			if abs32(r.X-colX[col]) > 0.05 || abs32(r.W-rTop0.W) > 0.05 {
				t.Fatalf("%s-bottom: last-row card %q (col=%d) rect=(X=%.4f W=%.4f) != col %d (X=%.4f W=%.4f)",
					tc.name, names[idx], col, r.X, r.W, col, colX[col], rTop0.W)
			}
		}
	}
}
