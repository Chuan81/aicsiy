**English** | [简体中文](zh-CN.md)

# Unreleased

This unreleased update introduces an opt-in **Low Resource Mode**, accelerates common image decoding and UI hot paths with zero Normal-mode quality or speed regression, adds byte-budgeted thumbnail caching and edge-triggered Gallery trimming, and wires native minimize/hide/restore hooks for deep background pause and reclamation (see the [User Guide](../../docs/GUIDE.md#low-resource-mode), [Development Guide](../../docs/DEVELOPMENT.md), and [Performance Benchmarks](../../docs/PERFORMANCE.md)).

## Added

- **Traditional Chinese (`zh-Hant`) & Japanese (`ja`) UI Support**: Added complete Taiwan Traditional Chinese (`繁體中文`) and Japanese (`日本語`) runtime localizations alongside `简体中文` and `English`, including automatic OS locale detection (`zh-Hant`/`zh-TW`/`zh-HK`/`zh-MO` → `zh-Hant`, `ja*` → `ja`), alias normalization in `settings.json`, a 5-option wrapping language selector in Settings, a 4-language Context Menu submenu, direct Command Palette entries with multilingual keywords, localized native dialogs/menus/Jump List, Inno Setup 7.1.1 installer languages, and macOS `CFBundleLocalizations` (`en`, `zh_CN`, `zh_TW`, `ja`).
- **Low Resource Mode** (`Settings → General → App & Window → Low Resource Mode`, default off; `settings.json` `low_resource_mode`):
  - Dynamically lowers Go `GOMEMLIMIT` (`384 → 224 MiB`, respecting user `GOMEMLIMIT` env overrides), halves `RingCache` (`192 → 96 MiB`), serializes primary decoding (`1` lane vs `2`), uses 1-image directional prefetch, caps large-image Fit previews at `1920px`, and tightens `ThumbStore` caps (`48 / 16 MiB` Default, `96 / 24 MiB` Gallery, `16 / 8 MiB` Hidden; `maxWorkers ≤ 2`; no Gallery overscan decode rows).
  - Demotes active `1:1` images to Fit previews when minimized/hidden and automatically re-promotes on restore.
  - Preserves UI appearance, ICC/HDR color management, and full settled/zoomed/edited/exported fidelity; only rapid browsing of `>1920px` images adds a brief settle delay (`120 ms` single-step / `150 ms` burst) before upgrading to full resolution.

## Changed

- **Faster Image Decoding Across Both Modes (Bit-Exact)**:
  - Replaced backward byte-by-byte 24-bit WIC unpacking with a zero-pool forward-unrolled `expandWIC24Rows` loop (eliminating transient strip-pool overhead while preserving mid-strip cancellation).
  - Added a direct 8bpp grayscale WIC strip decoder (`copyWIC8GrayStripToRGBAOriented`) supporting all orientations `1–8` with overlapping `CopyPixels` and per-strip cancellation.
  - Vectorized/SWAR-accelerated `copyAndDownsampleWICFitRGBA` and `copyAndDownsampleWICThumbStriped` (eliminating `ThumbStriped`'s full `dw*dh*4` `uint32` accumulator buffer).
  - Optimized `halveSharpRGBAWithMode` with a lazy 128 KiB Lanczos-3 `alphaPremulLin14` LUT, exact reciprocal tables, and unrolled opaque loops; added an integer `*image.YCbCr` fast path in `MakePreview`, parallelized `upsampleEXRPlane`, and removed duplicate `image.DecodeConfig` calls on prefetch.
- **Cache, Scheduler & UI Responsiveness**:
  - Added pre-decode LRU neighbor eviction and inline urgent full-resolution upgrades in `RingCache`, `estBytesAvg` reset on `Clear()`, and `TrimToIdle`.
  - Added byte-budgeted `ThumbStore` LRU (`SetMaxBytes`: Normal `32 / 64 / 12 MiB`, Low Resource `16 / 24 / 8 MiB`) and serialized extreme-allocation formats (`.jxl`, `.psd`, `.exr`, `.kra`, RAW, archives) to `1` concurrent worker even in Normal mode.
  - Lowered `thumbCapGallery` (`320 → 144`, still above `galleryPageSize=120`), added `48 ms` scroll-settle cache-only painting during fast Gallery scrolling, and made Gallery entry/exit trimming edge-triggered across all open/close paths.
  - Wired native OS `OnMinimize` / `OnHide` / `OnRestore` / `OnShow` hooks to pause display-color polling, `DirWatcher` fallback polls, and EXIF date-taken scans, cancel in-flight `MetaStore` work, and trigger synchronous GPU/cache reclamation (preserving active ruler endpoints).
  - Added idle/post-mode GPU trimming, centralized `exitCompareCleanup()`, `OnExitQuickEdit` cache disposal, `ReleaseResources()` on window close (cleaning `editExtraMap` and `wave2bStates`), batched recent-files persistence, deferred Inspector/Histogram grading during navigation bursts, zero-alloc closed-popover `historyEditCount()`, ASCII-fast `Playlist.FilterWithKind`, and O(1) zero-alloc `ShortcutAliasesFor`.

## Fixed

- **Inverted Compare Focus Priority**: Unfocused Compare slots no longer bypass navigation settle to steal decode bandwidth ahead of the focused slot.
- **Stale Folder-Scoped Caches**: Cleared `State.pageDims` and `Playlist` derived caches (`filterCache`, `pathIndex`, `animatedPaths`, `dims`) when switching folders or archives (preserving same-folder refreshes).
- **Inspector & Histogram Staleness**: Expanded Inspector spec cache invalidation keys for compare/archive/status transitions and tightened graded histogram/parade equality and drag coalescing.

## Maintenance

- **Tests**: Added targeted regression and unit tests (`gallery_thumbs_test.go`, `inspector_histogram_test.go`, `phase2_lifecycle_test.go`, `recent_batch_test.go`, `thumbs_scheduler_test.go`, `prefetch_test.go`, plus `TestExpandWIC24RowsParity` and `TestFastIntMathExactParity`).
- **Binary Sizes (Windows x64, stripped)**: `aicsiy.exe` is **`21.00 MiB`** (`22,018,560` bytes; `+0.15 MiB` / `+0.73%` vs `v1.3.2`'s `20.85 MiB` / `21,859,840` bytes, well below the 30 MiB cap); optional `aicsiy-raw.dll` is **`6.17 MiB`** and `aicsiy-thumb.dll` is **`4.65 MiB`**.
