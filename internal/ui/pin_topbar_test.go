package ui

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"aicsiy/internal/app"
	"aicsiy/internal/i18n"

	myui "github.com/egoist/mygo/ui"
)

func TestTopBarPinButtonHitTestActiveStateAndToasts(t *testing.T) {
	t.Setenv("AICSIY_LOOK", "windows")
	dir := t.TempDir()
	p1 := filepath.Join(dir, "01_scene.png")
	p2 := filepath.Join(dir, "02_scene.png")
	writeTestPNG(t, p1, 900, 600, color.RGBA{R: 48, G: 84, B: 120, A: 255})
	writeTestPNG(t, p2, 800, 600, color.RGBA{R: 120, G: 76, B: 48, A: 255})

	for _, lang := range []i18n.Lang{i18n.LangZH, i18n.LangEN} {
		t.Run(lang.Code(), func(t *testing.T) {
			host := &fakeHost{}
			st := app.NewState(host)
			st.Lang = lang
			st.SetThemeMode(app.ThemeDark)
			uiApp := NewAppUI(st)
			t.Cleanup(func() {
				st.Cache.Clear()
				uiApp.thumbStore.Clear()
			})

			const winW, winH = 1280, 800
			tt := myui.NewTester(uiApp.View, winW, winH)
			tt.SetDark(true)
			tt.Frame()
			tr := uiApp.tr()

			// 1. Welcome screen exposes top-right Pin button and toggles state + toast on click.
			pinTip := uiApp.tipSC(tr.PinTip, app.ShortcutPin)
			unpinTip := uiApp.tipSC(tr.UnpinTip, app.ShortcutPin)
			welcomePinR, ok := tt.Find(pinTip)
			if !ok {
				t.Fatalf("missing Welcome pin button %q", pinTip)
			}
			if err := tt.Click(pinTip); err != nil {
				t.Fatalf("click Welcome pin button: %v", err)
			}
			tt.Frame()
			if !st.Pinned || !st.Settings.AlwaysOnTop || !host.alwaysOnTop {
				t.Fatalf("expected Pinned=true after Welcome pin click: state=%v setting=%v host=%v",
					st.Pinned, st.Settings.AlwaysOnTop, host.alwaysOnTop)
			}
			if !tt.HasText(tr.ToastPinned) {
				t.Fatalf("expected pinned toast %q, texts=%v", tr.ToastPinned, tt.Texts())
			}
			if _, ok := tt.Find(unpinTip); !ok {
				t.Fatalf("expected pinned button label/tooltip to flip to %q", unpinTip)
			}
			if err := tt.Click(unpinTip); err != nil {
				t.Fatalf("click Welcome unpin button: %v", err)
			}
			tt.Frame()
			if st.Pinned || st.Settings.AlwaysOnTop || host.alwaysOnTop {
				t.Fatalf("expected Pinned=false after Welcome unpin click: state=%v setting=%v host=%v",
					st.Pinned, st.Settings.AlwaysOnTop, host.alwaysOnTop)
			}
			if !tt.HasText(tr.ToastUnpinned) {
				t.Fatalf("expected unpinned toast %q, texts=%v", tr.ToastUnpinned, tt.Texts())
			}

			// 1b. Right-click context menu on Welcome screen toggles pin with localized toast.
			tt.RightClickAt(640, 400)
			tt.Frame()
			if err := tt.Click(tr.MenuPin); err != nil {
				t.Fatalf("click Welcome context menu pin %q: %v", tr.MenuPin, err)
			}
			tt.Frame()
			if !st.Pinned || !host.alwaysOnTop || !tt.HasText(tr.ToastPinned) {
				t.Fatalf("Welcome context menu pin failed: pinned=%v host=%v texts=%v", st.Pinned, host.alwaysOnTop, tt.Texts())
			}
			tt.RightClickAt(640, 400)
			tt.Frame()
			if err := tt.Click(tr.MenuPin); err != nil {
				t.Fatalf("click Welcome context menu unpin %q: %v", tr.MenuPin, err)
			}
			tt.Frame()
			if st.Pinned || host.alwaysOnTop || !tt.HasText(tr.ToastUnpinned) {
				t.Fatalf("Welcome context menu unpin failed: pinned=%v host=%v texts=%v", st.Pinned, host.alwaysOnTop, tt.Texts())
			}

			// Wait for notice to expire before Inspect assertions.
			tt.Advance(1800 * time.Millisecond)
			tt.Frame()

			// 2. Inspect mode: Pin button sits at exact same X position right of Settings and left of Minimize.
			if !st.OpenPaths([]string{p1, p2}) {
				t.Fatal("OpenPaths failed")
			}
			waitReady(t, st)
			tt.Frame()

			inspectPinR, ok := tt.Find(pinTip)
			if !ok {
				t.Fatalf("missing Inspect pin button %q", pinTip)
			}
			if math.Abs(float64(inspectPinR.X-welcomePinR.X)) > 0.5 || math.Abs(float64(inspectPinR.Y-welcomePinR.Y)) > 0.5 {
				t.Fatalf("pin button shifted between Welcome (%+v) and Inspect (%+v)", welcomePinR, inspectPinR)
			}

			// Visual active state check in Dark theme: clicking pin illuminates button with accent tint.
			beforeImg := tt.Image()
			beforeBlue := meanRectBlueDelta(beforeImg, inspectPinR)
			if err := tt.Click(pinTip); err != nil {
				t.Fatalf("click Inspect pin button: %v", err)
			}
			tt.Frame()
			tt.Advance(140 * time.Millisecond)
			tt.Frame()
			afterImg := tt.Image()
			afterBlue := meanRectBlueDelta(afterImg, inspectPinR)
			if afterBlue <= beforeBlue+8.0 {
				t.Fatalf("expected pinned button to render accent visual state: beforeBlue=%.2f afterBlue=%.2f", beforeBlue, afterBlue)
			}
			if !tt.HasText(tr.ToastPinned) {
				t.Fatalf("expected pinned toast %q after Inspect button click, texts=%v", tr.ToastPinned, tt.Texts())
			}

			// 3. Keyboard shortcut (P) toggles Pin OFF and ON with localized toast feedback and wakes idle chrome.
			tt.Key(0, myui.KeyP)
			tt.Frame()
			if st.Pinned || host.alwaysOnTop {
				t.Fatalf("expected shortcut P to unpin: state=%v host=%v", st.Pinned, host.alwaysOnTop)
			}
			if !tt.HasText(tr.ToastUnpinned) {
				t.Fatalf("expected unpinned toast %q after shortcut P, texts=%v", tr.ToastUnpinned, tt.Texts())
			}

			tt.Key(0, myui.KeyP)
			tt.Frame()
			if !st.Pinned || !host.alwaysOnTop {
				t.Fatalf("expected shortcut P to pin: state=%v host=%v", st.Pinned, host.alwaysOnTop)
			}
			if !tt.HasText(tr.ToastPinned) {
				t.Fatalf("expected pinned toast %q after shortcut P, texts=%v", tr.ToastPinned, tt.Texts())
			}

			// 4. Consistent top-right visibility & clickability in Gallery, Quick Edit, and Settings modes.
			st.GalleryOpen = true
			tt.Frame()
			galPinR, ok := tt.Find(unpinTip)
			if !ok {
				t.Fatalf("missing Gallery pin button %q", unpinTip)
			}
			if math.Abs(float64(galPinR.X-inspectPinR.X)) > 0.5 {
				t.Fatalf("Gallery pin button shifted: inspect=%+v gallery=%+v", inspectPinR, galPinR)
			}
			st.GalleryOpen = false

			st.SetEditTab(app.EditTabAdjust)
			tt.Frame()
			editPinR, ok := tt.Find(unpinTip)
			if !ok {
				t.Fatalf("missing Quick Edit pin button %q", unpinTip)
			}
			if math.Abs(float64(editPinR.X-inspectPinR.X)) > 0.5 {
				t.Fatalf("Quick Edit pin button shifted: inspect=%+v edit=%+v", inspectPinR, editPinR)
			}
			if err := tt.Click(unpinTip); err != nil {
				t.Fatalf("click Quick Edit unpin button: %v", err)
			}
			tt.Frame()
			if st.Pinned || !tt.HasText(tr.ToastUnpinned) {
				t.Fatalf("Quick Edit unpin failed: pinned=%v texts=%v", st.Pinned, tt.Texts())
			}
			st.ExitQuickEdit()

			st.SettingsOpen = true
			tt.Frame()
			setPinR, ok := tt.Find(pinTip)
			if !ok {
				t.Fatalf("missing Settings top-bar pin button %q", pinTip)
			}
			if math.Abs(float64(setPinR.X-inspectPinR.X)) > 0.5 {
				t.Fatalf("Settings top-bar pin button shifted: inspect=%+v settings=%+v", inspectPinR, setPinR)
			}
			// Settings General toggle row also emits localized pin toast.
			st.SettingsCat = app.SettingsGeneral
			tt.Frame()
			if err := tt.Click(tr.SetPinTitle); err != nil {
				t.Fatalf("click Settings pin toggle row: %v", err)
			}
			tt.Frame()
			if !st.Pinned || !tt.HasText(tr.ToastPinned) {
				t.Fatalf("Settings pin toggle failed: pinned=%v texts=%v", st.Pinned, tt.Texts())
			}
			st.SettingsOpen = false
			tt.Frame()

			// 5. Command Palette toggle emits localized toast feedback.
			uiApp.setPaletteOpen(true)
			uiApp.paletteQuery = "pin"
			tt.Frame()
			if err := tt.Click(tr.CmdTogglePin); err != nil {
				t.Fatalf("click Command Palette toggle pin: %v", err)
			}
			uiApp.paletteQuery = ""
			tt.Frame()
			if st.Pinned || !tt.HasText(tr.ToastUnpinned) {
				t.Fatalf("Command Palette unpin failed: pinned=%v texts=%v", st.Pinned, tt.Texts())
			}

			// 6. Custom shortcut binding updates Pin button tooltip dynamically via tipSC.
			st.Settings.SetShortcut(app.ShortcutPin, app.KeyChord{Mods: myui.Alt, Key: myui.KeyP})
			tt.Frame()
			customTip := uiApp.topPinTip(tr)
			wantCustom := "Alt+P"
			if runtime.GOOS == "darwin" {
				wantCustom = "⌥P"
			}
			if !strings.Contains(customTip, wantCustom) {
				t.Fatalf("expected custom shortcut %q in pin tooltip, got %q", wantCustom, customTip)
			}
			if _, ok := tt.Find(customTip); !ok {
				t.Fatalf("missing pin button with updated custom shortcut label %q", customTip)
			}
		})
	}
}

func TestTopBarPinNarrowWindowsAndHIGBudgets(t *testing.T) {
	t.Setenv("AICSIY_LOOK", "windows")
	dir := t.TempDir()
	paths := make([]string, 6)
	for i := range paths {
		paths[i] = filepath.Join(dir, fmt.Sprintf("%02d_pin_layout_sample_long_filename.png", i+1))
		writeTestPNG(t, paths[i], 800, 600, color.RGBA{R: 55, G: 95, B: 135, A: 255})
	}

	widths := []int{640, 700, 760, 820, 900, 960, 1140, 1280}
	for _, w := range widths {
		t.Run(fmt.Sprintf("w%d", w), func(t *testing.T) {
			st := app.NewState(&fakeHost{})
			st.Lang = i18n.LangEN
			st.SetThemeMode(app.ThemeDark)
			uiApp := NewAppUI(st)
			t.Cleanup(func() {
				st.Cache.Clear()
				uiApp.thumbStore.Clear()
			})
			if !st.OpenPaths(paths) {
				t.Fatal("OpenPaths failed")
			}
			waitReady(t, st)

			tt := myui.NewTester(uiApp.View, w, 600)
			tt.SetDark(true)
			tr := uiApp.tr()
			win := myui.Rect{W: float32(w), H: 600}

			find := func(label string) myui.Rect {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("w=%d missing %q", w, label)
				}
				return r
			}
			winCtrls := func() myui.Rect {
				minR := find(tr.WinMinimize)
				clsR := find(tr.WinClose)
				return myui.Rect{X: minR.X, Y: minR.Y, W: (clsR.X + clsR.W) - minR.X, H: minR.H}
			}

			// Inspect mode
			tt.Frame()
			if uiApp.LastFrameAcrylicCount() != 0 {
				t.Fatalf("w=%d Inspect persistent topbar with Pin expected 0 acrylic passes, got %d", w, uiApp.LastFrameAcrylicCount())
			}
			assertNarrowDistinct(t, win,
				find(st.Playlist.Current()),
				find(tr.ModeGallery),
				find(tr.Edit),
				find(tr.PixelInspectorTitle),
				find(uiApp.tipSC(tr.DualCompareTip, app.ShortcutDualCompare)),
				find(uiApp.tipSC(tr.InspectorTip, app.ShortcutInspector)),
				find(uiApp.tipSC(tr.SettingsTip, app.ShortcutSettings)),
				find(uiApp.topPinTip(tr)),
				winCtrls(),
			)

			// Gallery mode
			st.GalleryOpen = true
			tt.Frame()
			if uiApp.LastFrameAcrylicCount() != 0 {
				t.Fatalf("w=%d Gallery persistent topbar with Pin expected 0 acrylic passes, got %d", w, uiApp.LastFrameAcrylicCount())
			}
			assertNarrowDistinct(t, win,
				find(tr.ModeGallery),
				find(tr.Edit),
				find(tr.GalleryFilterBtn),
				find(uiApp.tipSC(tr.SettingsTip, app.ShortcutSettings)),
				find(uiApp.topPinTip(tr)),
				winCtrls(),
			)
			st.GalleryOpen = false

			// Quick Edit mode
			st.SetEditTab(app.EditTabAdjust)
			tt.Frame()
			if uiApp.LastFrameAcrylicCount() != 0 {
				t.Fatalf("w=%d Quick Edit persistent topbar with Pin expected 0 acrylic passes, got %d", w, uiApp.LastFrameAcrylicCount())
			}
			assertNarrowDistinct(t, win,
				find(st.Playlist.Current()),
				find(tr.ModeInspect),
				find(tr.Undo),
				find(tr.HoldOriginal),
				find(uiApp.tipSC(tr.SettingsTip, app.ShortcutSettings)),
				find(uiApp.topPinTip(tr)),
				winCtrls(),
			)
		})
	}
}

func TestTopBarPinMacOSLook(t *testing.T) {
	t.Setenv("AICSIY_LOOK", "macos")
	st := app.NewState(&fakeHost{})
	st.Lang = i18n.LangZH
	uiApp := NewAppUI(st)
	tt := myui.NewTester(uiApp.View, 1280, 800)
	tt.Frame()
	tr := uiApp.tr()

	pinR, ok := tt.Find(uiApp.topPinTip(tr))
	if !ok {
		t.Fatalf("missing macOS top-right pin button")
	}
	setR, ok := tt.Find(uiApp.tipSC(tr.SettingsTip, app.ShortcutSettings))
	if !ok {
		t.Fatalf("missing macOS settings button")
	}
	if pinR.X < setR.X+setR.W-0.5 {
		t.Fatalf("expected macOS pin button right of settings: set=%+v pin=%+v", setR, pinR)
	}
	if rightMargin := float32(1280) - (pinR.X + pinR.W); math.Abs(float64(rightMargin-topBarEdgeInset)) > 1.5 {
		t.Fatalf("expected macOS pin button flush with topBarEdgeInset(%.1f), got %.2f", topBarEdgeInset, rightMargin)
	}
}

func TestPinVisualScreenshots(t *testing.T) {
	dir := os.Getenv("AICSIY_PIN_SHOTS")
	if dir == "" {
		t.Skip("set AICSIY_PIN_SHOTS to capture pin UI screenshots")
	}
	t.Setenv("AICSIY_LOOK", "windows")
	tmp := t.TempDir()
	imgPath := filepath.Join(tmp, "sample_photo.png")
	writeTestPNG(t, imgPath, 1000, 680, color.RGBA{R: 54, G: 92, B: 132, A: 255})

	st := app.NewState(&fakeHost{})
	st.Lang = i18n.LangZH
	st.SetThemeMode(app.ThemeDark)
	uiApp := NewAppUI(st)
	t.Cleanup(func() {
		st.Cache.Clear()
		uiApp.thumbStore.Clear()
	})
	if err := st.OpenPath(imgPath); err != nil {
		t.Fatal(err)
	}
	waitReady(t, st)

	tt := myui.NewTester(uiApp.View, 1280, 800)
	tt.SetDark(true)
	tt.Frame()
	saveTestPNG(t, dir, "pin_dark_unpinned.png", tt)

	tr := uiApp.tr()
	if err := tt.Click(uiApp.topPinTip(tr)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(140 * time.Millisecond)
	tt.Frame()
	saveTestPNG(t, dir, "pin_dark_pinned_toast.png", tt)

	st.SetThemeMode(app.ThemeLight)
	tt.SetDark(false)
	tt.Frame()
	tt.Advance(140 * time.Millisecond)
	tt.Frame()
	saveTestPNG(t, dir, "pin_light_pinned.png", tt)
}

func meanRectBlueDelta(img interface{ At(x, y int) color.Color }, r myui.Rect) float64 {
	x0, y0 := int(r.X)+1, int(r.Y)+1
	x1, y1 := int(r.X+r.W)-1, int(r.Y+r.H)-1
	var sum float64
	var count int
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			sum += float64(c.B) - float64(c.R)
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}
