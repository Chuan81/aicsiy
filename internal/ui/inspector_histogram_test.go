package ui

import (
	"context"
	"image/color"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"aicsiy/internal/app"
	"aicsiy/internal/cache"
	"aicsiy/internal/decoder"

	myui "github.com/egoist/mygo/ui"
)

func TestInspectorNavigationDefersAnalysisUntilSettle(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "a.png"), filepath.Join(dir, "b.png"), filepath.Join(dir, "c.png")}
	colors := make(map[string]color.NRGBA)
	for i, path := range paths {
		colors[path] = color.NRGBA{R: uint8(i * 80), G: 40, A: 255}
		writeTestPNG(t, path, 32, 32, color.RGBA(colors[path]))
	}
	for _, tc := range []struct {
		name  string
		low   bool
		width float32
	}{
		{"rapid", false, 300},
		{"low-resource", true, 245},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				st := app.NewState(&fakeHost{})
				// Keep long-lived platform decoder workers outside the fake clock.
				st.Cache = cache.NewRingCache(0, 1, func(_ context.Context, path string) (*decoder.Asset, error) {
					return &decoder.Asset{
						Path: path, Format: decoder.FormatPNG, FormatLabel: "PNG",
						Width: 32, Height: 32, Thumb: solidCloudThumb(colors[path]),
					}, nil
				}, nil)
				defer st.Cache.Clear()
				st.Settings.LowResourceMode = tc.low
				if !st.OpenPaths(paths) {
					t.Fatal("failed to open the image list")
				}
				if !tc.low && !st.JumpTo(1) {
					t.Fatal("failed to start rapid navigation")
				}
				if !st.JumpTo(2) {
					t.Fatal("failed to navigate to the last image")
				}
				synctest.Wait()
				_, asset, _ := st.CurrentAsset()
				delay := st.NavigationSettleRemaining()
				if asset == nil || delay <= 0 {
					t.Fatal("expected a decoded image during the navigation settle interval")
				}

				a := NewAppUI(st)
				defer a.thumbStore.Clear()
				st.SidebarOpen = true
				a.Recipe.Exposure = 0.5
				a.histChannel = 5
				tt := myui.NewTester(func(c *myui.Context) { a.buildInspectDrawer(c, tc.width) }, 320, 800)
				rec := a.metaStore.GetForAsset(paths[2], asset, cache.MetaCached)
				if rec.MetaDone || rec.PalDone || a.histCache.hist.Valid || a.paradeCache.valid {
					t.Fatal("inspector started analysis during navigation")
				}

				// Advance both clocks without forcing a frame. The drawer must
				// arrange its own wakeup even when navigation stops completely.
				time.Sleep(delay)
				tt.Advance(delay)
				synctest.Wait()
				if a.histCache.hist != computeGradedHistogram(asset.Thumb, a.Recipe) || !a.paradeCache.parade.Valid {
					t.Fatal("settle timer did not refresh the focused histogram and parade")
				}
				rec = a.metaStore.GetForAsset(paths[2], asset, cache.MetaCached)
				if rec.Meta.ModTime == "" || len(rec.Swatches) == 0 || !rec.Hist.Valid {
					t.Fatal("settled inspector did not populate the final image")
				}
			})
		})
	}
}

func TestQuickEditHistogramSharesBaseWithCurve(t *testing.T) {
	path := filepath.Join(t.TempDir(), "photo.png")
	writeTestPNG(t, path, 48, 32, color.RGBA{R: 104, G: 72, B: 42, A: 255})
	st := app.NewState(&fakeHost{})
	t.Cleanup(st.Cache.Clear)
	if err := st.OpenPath(path); err != nil {
		t.Fatal(err)
	}
	waitReady(t, st)
	a := NewAppUI(st)
	t.Cleanup(a.thumbStore.Clear)
	st.EnterQuickEdit(false)
	a.adjustUI.lightMode = 1
	_, asset, _ := st.CurrentAsset()
	done := make(chan struct{}, 4)
	a.metaStore = cache.NewMetaStore(func() { done <- struct{}{} })
	tt := myui.NewTester(func(c *myui.Context) { a.buildQuickEditDrawerView(c, 300) }, 320, 800)
	tt.Frame()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("missing base histogram")
	}
	tt.Frame()
	base := cache.ComputeHistogram(asset.Thumb)
	if !a.histCache.valid || a.histCache.hist != base {
		t.Fatal("the curve did not receive the base histogram")
	}
	a.Recipe.Exposure = 1
	tt.Frame()
	a.Recipe.Exposure = 0
	tt.Frame()
	if a.histCache.hist != base {
		t.Fatal("reset left a graded histogram in the curve editor")
	}
	if rec := a.metaStore.GetForAsset(path, asset, cache.MetaCached); rec.MetaDone || rec.PalDone {
		t.Fatal("adjustments requested EXIF or a palette")
	}
}

func TestHistogramDragCoalescesAndFinishesExactly(t *testing.T) {
	a := NewAppUI(app.NewState(&fakeHost{}))
	t.Cleanup(a.State.Cache.Clear)
	t.Cleanup(a.thumbStore.Clear)
	asset := &decoder.Asset{Thumb: solidCloudThumb(color.NRGBA{R: 97, G: 81, B: 65, A: 255})}
	a.histChannel = 5
	a.activeSliderDrag = "exposure"
	a.Recipe.Exposure = 0.5
	tt := myui.NewTester(func(c *myui.Context) { a.buildHistogramCard(c, asset, true) }, 300, 200)
	tt.Frame()
	first := a.histCache.hist
	a.Recipe.Exposure = 1
	tt.Frame()
	if a.histCache.hist != first || a.paradeCache.recipe.Exposure != 0.5 {
		t.Fatal("a second slider event in the same frame recomputed the scopes")
	}
	tt.Advance(40 * time.Millisecond)
	if a.histCache.hist != computeGradedHistogram(asset.Thumb, a.Recipe) || a.paradeCache.recipe.Exposure != 1 {
		t.Fatal("trailing slider position was lost")
	}

	// A late worker for an earlier slider position cannot replace the final
	// result, even when the release differs by less than the editor epsilon.
	a.histAsync.readyValid = true
	a.histAsync.readyThumb = asset.Thumb
	a.histAsync.readyRec = a.Recipe
	a.histAsync.readyHist = a.histCache.hist
	a.Recipe.Exposure += 0.00005
	a.activeSliderDrag = ""
	tt.Frame()
	if a.histCache.hist != computeGradedHistogram(asset.Thumb, a.Recipe) || a.paradeCache.recipe.Exposure != a.Recipe.Exposure {
		t.Fatal("slider release did not use the exact final grade")
	}
}
