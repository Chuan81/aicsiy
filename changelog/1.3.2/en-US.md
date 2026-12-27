**English** | [简体中文](zh-CN.md)

# 1.3.2 - 2026-12-27

This release adds a one-click **Pin Always On Top (`P`)** button in the top-right title bar, restores localized toast feedback across all pinning triggers, fixes gallery column misalignment on incomplete last rows and selected borders, significantly reduces cold-startup latency and large-image CPU spikes without compromising display speed, and improves Linux AppImage naming and POSIX locale detection (see the [User Guide](../../docs/GUIDE.md) and [Development Guide](../../docs/DEVELOPMENT.md)).

## Added

- **Top-Right One-Click Pin Always On Top Button (`P`)**: Added a persistent pushpin button to the right of Settings (left of window controls on Windows / flush top-right on macOS) across Welcome, Inspect, Gallery, Quick Edit, and Settings modes. Features outline/filled SVG states (`IconPin` / `IconPinFilled`) with an accent highlight when pinned, dynamic shortcut-aware bilingual tooltips, zero-acrylic persistent chrome, and narrow-window layout spacing (`640–1280px`) with no overlap.

## Changed

- **Startup Speed & Large-Image CPU Spike Optimization**:
  - **Single-Read Display Decode & Streaming FitProxy**: Added single-read `DecodeForDisplay` to eliminate double file reads/decodes on `FitProxy` misses, added header-only `DecodeConfig` pre-checks before opening WIC/ICC/EXIF, and enabled large (`>4.5 MP`) static PNG & WebP streaming strip downsampling (`copyAndDownsampleWICFitRGBA` using `<=6 MiB` pooled strips) instead of full-frame RGBA allocations.
  - **Lower Thread Contention & Lazy Initialization**: Replaced eager 6-thread WIC COM startup with a lazy on-demand pool (1 thread on cold start, max 4), capped row-parallel pixel workers (`<=6` with pixel threshold), built deferred `FitProxy` sub-mipmaps strictly on demand in `Asset.DisplayBitmap`, made directory push watcher & display change monitoring startup non-blocking, and guarded Filmstrip against duplicate local non-RAW decodes while `RingCache` is already loading.
  - **Measured Gains (16-thread Windows host)**: On a 24 MP PNG folder (10 images, filmstrip off), settled CPU dropped from `1.125–1.156s` to **`266ms`** (**~4.3× lower**) and cache RAM dropped from `147.7 MB` to **`23.9 MB`** (**6.2× lower**) with slightly faster wall time (`216–232ms` → `205–212ms`). 24 MP JPEG settled CPU dropped from `156–203ms` to **`63–78ms`** (**~2.5× lower**), and `<=4.5 MP` HEIC `FitProxy` miss overhead dropped from `24–26ms` to **`1ms`**.
- **Linux AppImage Packaging & Desktop Metadata**: Renamed AppImage artifacts to `Aicsiy-v1.3.2-x86_64.AppImage` and `Aicsiy-v1.3.2-aarch64.AppImage` (dropping the redundant `linux` token) and updated `.desktop` `Name=Aicsiy` to match AppImageHub conventions while keeping `Exec=aicsiy %U`, `Icon=aicsiy`, and `StartupWMClass=aicsiy`.

## Fixed

- **Gallery Column Misalignment on Incomplete Trailing Rows & Selection Borders**: Wrapped populated gallery tiles in unpadded, borderless flex slots (`gslot-*`) matching trailing empty placeholders so `Grow(1).Basis(0)` flexbox sizing produces identical column widths across every row (fixing cumulative rightward drift on incomplete last rows). Compensated inner padding by border width so normal (`1px`), current (`1.5px`), and multi-selected (`2px`) cards share identical outer bounds and inner inset, and aligned `KeyHome` scroll snapping to preserve `topPad`.
- **Missing Always On Top Toast Feedback**: Routed every pinning trigger — the new top-right button, `P` shortcut, Welcome & Stage context menus, Command Palette (`cmd-pin`), and Settings toggle — through a unified `AppUI.togglePin` helper so toggling Always On Top consistently emits localized `ToastPinned` / `ToastUnpinned` feedback and wakes chrome immediately.
- **Linux POSIX Locale Detection & Empty-Canvas Hint**: Added `resolveOSPreferredLanguages` on Linux to fall back through `LC_ALL`, `LC_MESSAGES`, `LANG`, and `LANGUAGE` (treating `C`/`C.UTF-8`/`POSIX` and bare environments as English) and refined the English empty-canvas hint wording (`"Drop a photo here, or press Ctrl+O to open"`) without altering the minimalist layout.

## Maintenance

- **Tests & Benchmarks**: Added regression tests for gallery column alignment across densities/resizes, top-right pin button hit-testing/active states/toasts/narrow layouts, Linux POSIX locale resolution, AppImage asset matching without `"linux"`, single-read `DecodeForDisplay`, and startup/CPU optimizations.
- **Binary Sizes & Screenshots**: Windows x64 `aicsiy.exe` is **`20.85 MiB`** (`21,859,840` bytes, below the 30 MiB cap), `aicsiy-raw.dll` is **`6.17 MiB`**, and `aicsiy-thumb.dll` is **`4.65 MiB`**; refreshed all 21 headless GPU screenshots.
