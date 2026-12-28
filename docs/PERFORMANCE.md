[← aicsiy](../README.md) · [User Guide](GUIDE.md) · [Development](DEVELOPMENT.md) · **Performance** · [Changelog](../CHANGELOG.md) | [简体中文](PERFORMANCE.zh-CN.md)

# Desktop Performance & Visual Verification

[v1.4.0 vs v1.3.2 (d337f13)](#v140-vs-v132-d337f13-performance-memory--binary-size-benchmarks) · [v1.3.0 Pre-Release (fac58e3) vs v1.2.0](#v130-pre-release-fac58e3-vs-v120-performance-memory--binary-size-benchmarks) · [v1.2.0 vs v1.1.6 RAW, Thumbnails & Accuracy](#v120-vs-v116-raw-thumbnail-grading-color-accuracy--size-benchmarks) · [v1.1.3 vs v1.1.2 Memory Overhaul](#v113-vs-v112-zero-loss-memory-optimization-benchmarks) · [v1.1.2 vs v1.1.1 Overhaul](#v112-vs-v111-memory--smoothness-benchmarks) · [Opening, Browsing & Export](#opening-browsing--export) · [Seven Workspaces](#seven-workspaces) · [Visual Equivalence & Binary Size](#visual-equivalence-binary-size--platform-coverage) · [Reproducing](#reproducing)

## v1.4.0 vs v1.3.2 (d337f13) Performance, Memory & Binary Size Benchmarks

Head-to-head **AC-only** verification on an Intel Core Ultra 9 285H (16 logical CPUs, 32 GiB RAM, Windows 11, Go `1.27.4`, `CGO_ENABLED=0`), with every single run verified plugged in on AC power (`ACLineStatus=1`, `SystemStatusFlag=0`, `100%`, `power_stable=1`). No battery-power measurements are mixed into these tables. We compare **`v1.3.2` (`ec2fee7`, Normal mode)** against **`d337f13` (Normal mode)** and **`d337f13` (Low Resource Mode)** across a rotated 3-way 2-logical-core end-to-end suite (72 runs: 1 warmup + 3 rounds, `1267×813`, `MyGoWindow` HWND verified) and 16-core serial Go microbenchmarks (`-p 1 -benchtime=500ms -count=5`).

`d337f13` adds **Low Resource Mode**, dynamic `GOMEMLIMIT` (`384 MiB` Normal / `224 MiB` Low Resource), dynamic `RingCache` (`192 MiB` / `96 MiB`) with pre-decode LRU eviction and inline urgent full-res upgrades, byte-budgeted `ThumbStore` with extreme-alloc format serialization, native OS `OnMinimize`/`OnHide`/`OnRestore`/`OnShow` hooks pausing display-color and background directory/EXIF scans, edge-triggered Gallery/Compare/QuickEdit GPU trim, zero-pool backward 4-pixel-unrolled `expandWIC24Rows`, direct `wicPix8bppGray` WIC strips, SWAR double-buffered `copyAndDownsampleWICFitRGBA` + streaming-carry `ThumbStriped`, lazy 128 KiB `alphaPremulLin14` LUT, integer YCbCr `MakePreview`, parallel `upsampleEXRPlane`, O(1) `ShortcutAliasesFor`, ASCII-fast `FilterWithKind`/`fuzzyMatch`, and zero-alloc `historyEditCount()`.

### 1. 2-Logical-Core AC End-to-End Suite (`v1.3.2` Normal vs `d337f13` Normal & Low Resource, 3-Round Medians)

| Scenario | Variant | Busy% *(1.2s)* | CPU *(s)* | Ready | Settle *(ms)* | Peak WS *(MiB)* | Steady WS *(MiB)* | Peak Priv *(MiB)* | Steady Priv *(MiB)* | AllocΔ *(MiB)* | GC | Cache *(MiB)* | Thumbs |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `fit_flip` *(8×5K JPEG, 12@100ms)* | `v1.3.2` Normal | 36.5% | 0.891 | 12/12 | 2.1 | 377.0 | 370.6 | 363.8 | 350.9 | 228.7 | 4 | 68.1 | 8 |
| `fit_flip` | `d337f13` Normal | **26.0%** *(-28.8%)* | **0.672** *(-24.6%)* | 12/12 | **1.2** | 375.8 | 370.7 | 363.9 | 351.8 | 228.4 | 4 | 68.1 | 8 |
| `fit_flip` | `d337f13` Low | **23.4%** *(-35.9%)* | **0.578** *(-35.1%)* | 12/12 | **0.0** | **259.9** *(-31.1%)* | **259.0** | **240.9** *(-33.8%)* | **239.6** | **144.7** *(-36.7%)* | 10 | **20.2** | 8 |
| `actual_flip` *(1:1, 12@100ms)* | `v1.3.2` Normal | 69.0% | 1.656 | **7/12** | 96.5\* | 908.1 | 889.3 | 949.2 | 872.4 | 1,095.7 | 8 | 191.0 | 6 |
| `actual_flip` | `d337f13` Normal | **18.9%** *(-72.6%)* | **0.641** *(-61.3%)* | **12/12**† | 275.1† | **818.2** *(-9.9%)* | **817.4** | **799.5** *(-15.8%)* | **799.5** | **188.7** *(-82.8%)* | **1** | **106.2** | 8 |
| `actual_flip` | `d337f13` Low | **18.2%** *(-73.6%)* | **0.641** *(-61.3%)* | **12/12** | 260.5 | **503.2** *(-44.6%)* | **502.4** | **483.7** *(-49.0%)* | **483.6** | **195.6** *(-82.1%)* | 8 | **95.8** | 8 |
| `gallery_mix` *(28 samples)* | `v1.3.2` Normal | — | 0.672 | — | — | 523.1 | 306.1‡ | 628.4 | 299.8 | 210.8 | 5 | 65.4 | 28 |
| `gallery_mix` | `d337f13` Normal | — | 0.734 | — | — | **402.2** *(-23.1%)* | 373.7‡ | **526.0** *(-16.3%)* | 365.2 | 221.1 | 8 | **17.4** | 28 |
| `gallery_mix` | `d337f13` Low | — | 0.688 | — | — | **330.0** *(-36.9%)* | 317.0‡ | **361.4** *(-42.5%)* | 303.4 | 220.8 | 9 | **10.1** | 28 |
| `compare_1to1` | `v1.3.2` Normal | — | 0.422 | — | — | 706.5 | 705.7 | 687.2 | 687.2 | 201.6 | 2 | 95.8 | 4 |
| `compare_1to1` | `d337f13` Normal | — | 0.406 | — | — | 719.5 | 716.6 | 701.6 | 699.0 | **177.0** *(-12.2%)* | 2 | 146.9 | 4 |
| `compare_1to1` | `d337f13` Low | — | 0.406 | — | — | **502.4** *(-28.9%)* | **501.6** | **482.8** *(-29.7%)* | **482.8** | **149.5** *(-25.8%)* | 3 | 95.8 | 4 |
| `quickedit` | `v1.3.2` Normal | — | 0.219 | — | — | 415.1 | 414.2 | 405.6 | 405.6 | 118.9 | 1 | 146.3 | 1 |
| `quickedit` | `d337f13` Normal | — | 0.281 | — | — | **406.9** *(-2.0%)* | **406.1** | **397.4** *(-2.0%)* | **397.1** | **111.5** *(-6.2%)* | 1 | 146.6 | 1 |
| `quickedit` | `d337f13` Low | — | 0.250 | — | — | **375.0** *(-9.7%)* | **374.2** | **365.5** *(-9.9%)* | **365.5** | **111.6** *(-6.1%)* | 1 | **95.2** | 1 |
| `minimize_idle` *(5s min)* | `v1.3.2` Normal | — | 0.031 | — | — | 763.8 | 448.7 | 745.2 | 429.8 | — | — | 95.8 | 4 |
| `minimize_idle` | `d337f13` Normal | — | 0.062 | — | — | 824.0 | 441.7 | 804.4 | 420.9 | — | — | 95.8 | 4 |
| `minimize_idle` | `d337f13` Low | — | 0.031 | — | — | **581.7** *(-23.8%)* | 497.3 | **621.7** *(-16.6%)* | 479.2 | — | — | **25.0** | 4 |

*\*`actual_flip v1.3.2` decoded full 5K frames mid-burst (`1,095.7 MiB` allocated, `69.0%` CPU, only `6–9/12` ready); `96.5 ms` measures from step 12 without a `FitProxy`→full settle phase. `d337f13` serves instant `FitProxy` previews (`0.0–1.0 ms` on `12/12` flips) and upgrades to full-resolution `L0` after the burst settles (`~252–275 ms`).*
*†`actual_flip d337f13` Normal: rounds 1 & 3 hit `12/12` ready (`252.8 ms`, `275.1 ms`); round 2 had one OS scheduling stall (`4/12`, `894.9 ms`, `busy=18.9%`).*
*‡`gallery_mix` Steady WS: `v1.3.2` had `postHeapReleased=114.4 MiB` vs `d337f13` Normal `7.7 MiB` / Low `12.2 MiB` depending on whether the `3.5s` `idleMemTimer` `FreeOSMemory()` fired before the `t+4.5s` sample; peak WS/Priv dropped sharply.*
*`minimize_idle` (`hidden_seen=1` verified on all 9/9 runs): `v1.3.2` Normal `191.7 → 95.8 → 191.0 MiB` (`minEndWS=341.2 MiB`), `d337f13` Normal `191.7 → 95.8 → 191.0 MiB` (`minEndWS=342.4 MiB`), `d337f13` Low **`95.8 → 25.0 → 95.8 MiB` (-73.9% cache while minimized)**, **`minEndWS=281.7 MiB` (-17.4%)**, `minEndPrv=261.6 MiB` (-18.6%).*

### 2. 16-Core AC Go Microbenchmarks (`v1.3.2` `ec2fee7` vs `d337f13`, `-p 1 -benchtime=500ms -count=5` Medians)

| Benchmark | `v1.3.2` *(ms)* | `d337f13` *(ms)* | Δ Time | `v1.3.2` *(B/op)* | `d337f13` *(B/op)* | Δ B/op |
|---|---:|---:|---:|---:|---:|---:|
| `DecodeForDisplayLargePNG/FitProxyDisplay` | 61.062 | **33.160** | **-45.7%** | 16,239,160 | **14,715,179** | **-9.4%** |
| `DecodeForDisplayLargePNG/FullDecode` | 62.127 | 66.750 | +7.4% | 134,128,064 | **130,036,943** | **-3.1%** |
| `HalveSharpRGBA/alpha` | 59.597 | **25.161** | **-57.8%** | 18,777,991 | 18,788,692 | +0.1% |
| `HalveSharpRGBA/opaque` | 15.239 | **14.896** | **-2.2%** | 18,728,443 | 18,742,513 | +0.1% |
| `WICOrientDecode/GrayJPEG12MP_o1` | 79.295 | **21.971** | **-72.3%** | 48,005,768 | 48,541,798 | +1.1% |
| `WICOrientDecode/GrayJPEG12MP_o6` | 78.449 | **21.915** | **-72.1%** | 50,361,958 | **48,778,148** | **-3.1%** |
| `WICOrientDecode/JPEG24MP_o1` | 57.094 | **56.001** | **-1.9%** | 99,699,778 | **96,007,808** | **-3.7%** |
| `WICOrientDecode/JPEG24MP_o3` | 66.702 | **56.023** | **-16.0%** | 99,700,476 | 99,598,207 | -0.1% |
| `WICOrientDecode/JPEG24MP_o6` | 59.146 | **58.673** | -0.8% | 100,123,720 | 99,713,575 | -0.4% |
| `WICOrientDecode/JPEG24MP_o8` | 56.595 | 62.606 | +10.6% | 100,174,670 | 100,636,077 | +0.5% |
| `WICOrientDecode/PNG12MP_o1` | 47.810 | 48.822 | +2.1% | 48,006,024 | 48,006,056 | 0.0% |
| `WICOrientDecode/PNG12MP_o6` | 47.646 | 47.991 | +0.7% | 50,751,110 | 51,433,798 | +1.3% |
| `WICOrientDecode/TIFF12MP_o1` | 63.531 | 63.281 | -0.4% | 48,005,778 | 48,005,780 | 0.0% |
| `WICOrientDecode/TIFF12MP_o6` | 64.026 | **62.279** | -2.7% | 51,604,757 | 50,751,234 | -1.7% |
| `FirstDrawable/.jpg` | 61.326 | 68.330 | +11.4% | 106,448,993 | **102,480,620** | **-3.7%** |
| `FirstDrawable/.cr3` | 13.679 | 14.088 | +3.0% | 11,608,004 | **10,698,951** | **-7.8%** |
| `FirstDrawable/.dng` | 5.622 | 6.950 | +23.6% | 4,455,039 | **4,053,940** | **-9.0%** |
| `FirstDrawable/.exr` | 5.718 | 6.870 | +20.1% | 11,978,912 | 11,962,506 | -0.1% |
| `DecodeThumbnail/01_layered_rgba.psd` | 0.436 | **0.220** | **-49.5%** | 136,863 | 136,470 | -0.3% |
| `DecodeThumbnail/01_polar_lights_5k.jpg` | 0.831 | **0.803** | -3.4% | 317,523 | 319,793 | +0.7% |
| `DecodeThumbnail/02_mountain_wilderness.png` | 20.145 | **19.595** | -2.7% | 5,030,140 | 4,930,715 | -2.0% |
| `DecodeThumbnail/03_clouds_ocean_drone.webp` | 56.335 | 64.843 | +15.1% | 3,436,154 | **2,922,849** | **-14.9%** |
| `DecodeThumbnail/09_sea_of_clouds_peaks.avif` | 27.824 | 28.697 | +3.1% | 1,701,844 | **325,324** | **-80.9%** |
| `DecodeThumbnail/10_ocean_shore_waves.heic` | 100.324 | 108.466 | +8.1% | 2,093,177 | 3,154,907 | +50.7% |
| `DecodeThumbnail/12_forest_clearing_aerial.jxl` | 47.917 | 48.827 | +1.9% | 67,104,101 | 67,103,694 | 0.0% |
| `DecodeThumbnail/13_hdr_carrots_aswf.exr` | 3.420 | **3.342** | -2.3% | 5,802,028 | 5,777,662 | -0.4% |
| `DecodeThumbnail/14_beach_mountain.dds` | 3.087 | **2.779** | **-10.0%** | 5,855,483 | 5,855,071 | 0.0% |
| `DecodeThumbnail/18_mailboxes_krita_doc.kra` | 0.908 | 0.961 | +5.8% | 327,467 | 326,114 | -0.4% |
| `DecodeThumbnail/21_canon_eos_r6.cr3` | 3.418 | **3.299** | -3.5% | 615,899 | 616,317 | +0.1% |
| `DecodeThumbnail/22_nikon_d3.nef` | 8.277 | **7.312** | **-11.7%** | 809,142 | 808,782 | 0.0% |
| `DecodeThumbnail/24_apple_iphone_se.dng` | 1.564 | 1.660 | +6.1% | 353,276 | 352,721 | -0.2% |
| `GalleryFilter/query=` *(10k items)* | 0.185 | **0.129** | **-30.0%** | 401,408 | 401,408 | 0.0% |
| `GalleryFilter/query=im78旅` | 0.490 | **0.351** | **-28.3%** | 40,704 | 40,704 | 0.0% |
| `WorkspaceFrame/viewer` | 0.046 | **0.044** | -4.0% | 5,369 | **4,361** | **-18.8%** |
| `WorkspaceFrame/inspector`\* | 0.155 | **0.146** | **-5.8%** | 14,062 | **6,492** | **-53.8%** |
| `WorkspaceFrame/adjust` | 0.174 | 0.198 | +13.7% | 19,684 | **13,315** | **-32.4%** |
| `WorkspaceFrame/crop` | 0.163 | 0.173 | +6.1% | 14,457 | **12,953** | **-10.4%** |
| `WorkspaceFrame/annotate` | 0.098 | 0.101 | +2.9% | 10,865 | **9,361** | **-13.8%** |
| `WorkspaceFrame/gallery` | 0.034 | 0.036 | +5.2% | 2,352 | 2,368 | +0.7% |
| `WorkspaceFrame/settings` | 0.150 | **0.146** | -2.6% | 3,152 | 3,240 | +2.8% |
| `MakePreview24MP` *(d337f13 only)* | — | 2.802 | — | — | 737,810 | — |
| `MakePreviewNRGBA` *(d337f13 only)* | — | 1.596 | — | — | 721,364 | — |

*\*`WorkspaceFrame/inspector`: the initial batch hit an E-core scheduling burst (`0.241–0.388 ms`); an immediate `-p 1 -count=5` recheck gave clean `0.143–0.161 ms` (median `0.146 ms` at `6,492 B / 108 allocs` vs `v1.3.2` `14,062 B / 131 allocs`). `MakePreview24MP` / `MakePreviewNRGBA` were missed by the `v1.3.2` regex and are reported for `d337f13` only.*

### 3. Stripped Release Binary & Optional DLL Sizes (`v1.4.0` vs `d337f13` vs `v1.3.2`)

Built with exact `scripts/build.ps1` flags (`CGO_ENABLED=0`, `-trimpath -buildvcs=false -tags "mygo_nowebview,mygo_noinspector,mygo_nodownload,aicsiy_precompiled_shaders" -ldflags "-s -w -buildid= -X github.com/egoist/mygo.production=1 -H=windowsgui"`):

| Artifact | `v1.3.2` (`ec2fee7`) | `d337f13` *(perf bench)* | `v1.4.0` *(final)* | Δ vs `v1.3.2` / Budget |
|---|---:|---:|---:|---|
| `aicsiy.exe` *(Windows `amd64`)* | 21,859,840 B *(20.85 MiB)* | 22,018,560 B *(21.00 MiB)* | **22,147,072 B *(21.12 MiB)*** | `+287,232 B` (`+0.27 MiB` / `+1.31%`), **8.88 MiB** below 30 MiB cap |
| `aicsiy-windows-arm64.exe` | — | — | **19,559,936 B *(18.65 MiB)*** | **11.35 MiB** below 30 MiB cap |
| `aicsiy-darwin-amd64` | — | — | **26,550,592 B *(25.32 MiB)*** | **4.68 MiB** below 30 MiB cap |
| `aicsiy-darwin-arm64` | — | — | **23,913,330 B *(22.81 MiB)*** | **7.19 MiB** below 30 MiB cap |
| `aicsiy-linux-amd64` | — | — | **25,698,531 B *(24.51 MiB)*** | **5.49 MiB** below 30 MiB cap |
| `aicsiy-linux-arm64` | — | — | **23,003,363 B *(21.94 MiB)*** | **8.06 MiB** below 30 MiB cap |
| `aicsiy-raw.dll` *(ABI v4)* | 6,471,168 B *(6.17 MiB)* | 6,471,168 B *(6.17 MiB)* | **6,471,168 B *(6.17 MiB)*** | Unchanged, **1.83 MiB** below 8 MiB DLL budget |
| `aicsiy-thumb.dll` | 4,873,216 B *(4.65 MiB)* | 4,873,216 B *(4.65 MiB)* | **4,873,216 B *(4.65 MiB)*** | Unchanged, **3.35 MiB** below 8 MiB DLL budget |

### Limitations

All results above were collected on an Intel Core Ultra 9 285H (hybrid P/E-core laptop CPU, 32 GiB RAM, NVMe SSD, AC power). Hybrid-core scheduling introduces modest variance across isolated short Go microbenchmarks (`FirstDrawable`, `JPEG24MP_o8`, `adjust`). No physical 4 GiB RAM host, legacy dual-core iGPU, spinning HDD, or battery-only delta was tested in this AC-only suite.

## v1.3.0 Pre-Release (fac58e3) vs v1.2.0 Performance, Memory & Binary Size Benchmarks

Head-to-head verification on the same Intel Core Ultra 9 285H (16 logical CPUs, 31.4 GiB RAM, Intel Arc 140T Laptop GPU, Windows 11 `10.0.26300`, Go `1.27.4`, `CGO_ENABLED=0`, plugged in on AC power `PowerLineStatus=Online`), comparing the **`v1.3.0` pre-release (`fac58e3`)** against the official **`v1.2.0`** portable build (`aicsiy-v1.2.0-windows-amd64-portable.zip`). This cycle delivers deferred empty-window shader precompilation, `RingCache.PrimaryFitOnDemand` viewport-sized `FitProxy` opening (upgrading to full-resolution `L0` on demand for zoom/edit/pixel loupe), `ThumbStore` CPU `e.rgba` release + atomic-timestamp lazy LRU + evictable GPU VRAM reclamation, zero-STW `runtime/metrics` committed-heap idle return (`3.5s`), lazy `aicsiy-raw.dll` loading (zero DLL load on non-RAW opens), RAW ABI v4 (reusable handles, AVX2 **RCD** demosaicing, Fujifilm **X-Trans Markesteijn** and SuperCCD **Catmull-Rom 16-tap** anti-ringing, DNG `OpcodeList2`/`HueSatMap`/`ToneCurve`), cached 17⁴ CMYK ICC LUTs, and a pure-Go lossy **VP8** WebP encoder.

### 1. Live Windows Process Memory (`v1.2.0` vs `fac58e3`, Isolated Portable Runs, 3-Run Medians)

Each scenario ran 3 independent fresh OS processes in an isolated portable directory (`$env:TEMP\aicsiy-mem-bench`, containing `aicsiy.exe`, `aicsiy-raw.dll`, and `portable.txt`, with state reset before every run) against identical test inputs. `WorkingSet64` and `PrivateMemorySize64` were sampled via `System.Diagnostics.Process`, verifying **`0`** loaded instances of `d3dcompiler_47.dll` across every run.

| Scenario (Fresh OS Process, 3-Run Median) | `v1.2.0` `WorkingSet64 / Private` | `v1.3.0` pre (`fac58e3`) `WorkingSet64 / Private` | Δ |
|---|---:|---:|---:|
| **Empty Window (5s idle)** | 97.51 / 129.14 MiB *(`d3dcompiler=0`, `raw=0`)* | **97.72 / 129.52 MiB** *(`d3dcompiler=0`, `raw=0`)* | Parity (deferred startup shaders; `0` `d3dcompiler_47.dll`) |
| **Single 5K JPEG (6s idle)** | 237.30 / 282.43 MiB *(`raw=1`)* | **170.74 / 216.55 MiB** *(`raw=0`)* | **-28.0% / -23.3%** (-**66.6 MiB** · zero `aicsiy-raw.dll` load) |
| **Single 5K JPEG Minimized (3s)** | 156.67 / 201.06 MiB | **149.71 / 194.47 MiB** | **-4.4% / -3.3%** (-7.0 MiB) |
| **28-Image Sample Folder (6s idle)** | 304.91 / 348.16 MiB | **219.59 / 263.59 MiB** | **-28.0% / -24.3%** (-**85.3 MiB**) |
| **28-Image Sample Folder Minimized (3s)** | 173.18 / 215.70 MiB | **166.71 / 209.64 MiB** | **-3.7% / -2.8%** (-6.5 MiB) |
| **8× 24MP Synthetic Textured JPEG Folder (6s idle)** | 328.46 / 374.43 MiB *(`raw=1`)* | **202.62 / 248.39 MiB** *(`raw=0`)* | **-38.3% / -33.7%** (-**125.8 MiB** · `PrimaryFitOnDemand`) |
| **8× 24MP Synthetic Textured JPEG Folder Minimized (3s)** | 166.73 / 212.36 MiB | **151.44 / 196.47 MiB** | **-9.2% / -7.5%** (-15.3 MiB) |

*Single 5K JPEG ran in a standalone 1-file folder (`01_polar_lights_5k.jpg`, `5278×3519`). The 8× 24MP folder contains 8 deterministic Pillow-generated `6000×4000` textured-noise JPEGs (`15.35–21.66 MiB` each). `fac58e3` also eliminates premature `HasFastRAWBackend()` / `aicsiy-raw.dll` loading on pure-JPEG opens (`raw=0` confirmed for both Single 5K and 8× 24MP).*

### 2. 9-Camera Full-Sensor RAW Development (`v1.2.0` ABI v3 → `fac58e3` ABI v4 RCD / SuperCCD Catmull-Rom)

| Camera RAW Sample | `v1.2.0` ABI v3 `BenchmarkRAWDevelop` *(ms / B/op)* | `fac58e3` ABI v4 `BenchmarkRAWDevelop` *(Handle Reuse, ms / B/op)* | `v1.2.0` Rust Cold Half *(ms)* | `fac58e3` Rust Cold Half / Full *(ms, 5-Run Median)* | Highlights |
|---|---:|---:|---:|---:|---|
| `20_canon_eos_1000d.cr2` | 95.9 *(55.5 MB)* | **32.57 *(55.0 MB)*** | 129.0 *(full 111.3)* | **111.5 / 98.0** | **2.94×** faster reuse · cold half/full **12–14% faster** (with RCD) |
| `21_canon_eos_r6.cr3` | 150.5 *(108.1 MB)* | **53.02 *(108.3 MB)*** | 105.9 | **129.9 / 152.1** | **2.84×** faster reuse · full-res upgraded to AVX2 RCD at parity |
| `22_nikon_d3.nef` | 96.3 *(66.2 MB)* | **31.02 *(65.9 MB)*** | 66.3 | **66.1 / 98.0** | **3.10×** faster reuse · cold half parity |
| `23_sony_alpha_a200.arw` | 132.9 *(55.6 MB)* | **31.08 *(54.9 MB)*** | 112.5 | **110.1 / 134.7** | **4.28×** faster reuse · cold half -2.1% |
| `24_apple_iphone_se.dng` | 47.3 *(66.8 MB)* | **33.53 *(66.3 MB)*** | 24.2 | **22.5 / 53.5** | **1.41×** faster reuse · cold half -7.0% (+ DNG GainMap/HueSatMap) |
| `25_fujifilm_finepix_s5200.raf` | 50.9 *(28.5 MB)* | **45.02 *(28.4 MB)*** | 39.4 | **56.3 / 63.8** | **1.13×** faster reuse · SuperCCD 45° upgraded to Catmull-Rom 16-tap |
| `26_olympus_e510.orf` | 171.8 *(55.4 MB)* | **26.04 *(54.7 MB)*** | 151.5 | **144.1 / 168.8** | **6.60×** faster reuse · cold half -4.9% |
| `27_panasonic_lumix_lx7.rw2` | 37.7 *(54.8 MB)* | **25.31 *(54.6 MB)*** | 18.2 | **18.2 / 42.3** | **1.49×** faster reuse · cold half parity |
| `28_pentax_k200d.pef` | 82.6 *(55.1 MB)* | **26.13 *(55.0 MB)*** | 60.5 | **57.5 / 81.5** | **3.16×** faster reuse · cold half -5.0% |

*ABI v4 introduces a 1-slot 5s idle-expiring `PreparedRaw` handle cache (eliminating bitstream re-decompression across `FitProxy` half-size first paint → full-res `L0` upgrade / 16-bit export), so steady-state `BenchmarkRAWDevelop` measures handle-reused AVX2 RCD demosaic + Go `Asset` + 14-bit linear mipmaps (**1.13×–6.60×** faster than `v1.2.0`). Cold uncached pure-Rust timings are 5-run serial medians from `cargo test --release test_all_9_raw_samples_parity_and_speed` (all 9 RAWs pass with `shift = 0.06–0.79` and `mae8x8 = 0.10–1.43`). Fujifilm `S5200` (`.raf`) cold half-size moved from `39.4 ms` to `56.3 ms` due to upgrading 45° SuperCCD resampling to 16-tap Catmull-Rom with anti-ringing.*

### 3. In-App Thumbnails, Grading, New ICC / VP8 Benchmarks & UI Frame Benchmarks

Serial Go microbenchmarks (`-p 1 -count 5 -modfile build/go.hdr.mod`, 5-run medians) measured on the same plugged-in host (codec/grading/ICC/Rust hot paths are identical across `c6aca94` and `fac58e3`, with `B/op` and `allocs/op` verified unchanged on `fac58e3`):

| Benchmark | `v1.2.0` Baseline | `fac58e3` (5-Run Median) | Notes / Δ |
|---|---:|---:|---|
| **`BenchmarkApplyCMYKICC` (512×512 CMYK)** | — *(per-pixel ref `4.99 ms`)* | **`LUT17_Cached` `0.645 ms`** *(`1.02 MiB / 21 allocs`)* | **7.7× speedup** via cached 17⁴ 4D LUT vs `PerPixel_Ref` (`4.99 ms`) |
| **`BenchmarkDecodeThumbnail/01_polar_lights_5k.jpg`** | 0.83 ms | **0.853 ms** *(`310 KiB / 60 allocs`)* | Parity |
| **`BenchmarkDecodeThumbnail/02_mountain_wilderness.png`** | 19.2–19.6 ms | **19.88 ms** *(`5.32 MB / 62 allocs`)* | Parity |
| **`BenchmarkDecodeThumbnail/03_clouds_ocean_drone.webp`** | 55.2–58.9 ms | **56.26 ms** *(`1.64 MB / 51 allocs`)* | Parity |
| **`BenchmarkDecodeThumbnail/09_sea_of_clouds_peaks.avif`** | 25.4–27.3 ms | **27.65 ms** *(`1.34 MB / 102 allocs`)* | Parity |
| **`BenchmarkDecodeThumbnail/10_ocean_shore_waves.heic`** | 94.6–95.4 ms | **98.82 ms** *(`3.67 MB / 82 allocs`)* | Parity |
| **`BenchmarkDecodeThumbnail/12_forest_clearing_aerial.jxl`** | 24.3 ms *(74.5 MB)* | **45.66 ms *(67.1 MB / 318 allocs)*** | **-10% B/op**; `decodeJXLThumbLowMem` caps `lowThreads=1` for `>4.5MP` to bound concurrent gallery VarDCT scratch RAM |
| **`BenchmarkDecodeThumbnail/13_hdr_carrots_aswf.exr`** | 2.76 ms *(1.1k allocs)* | **3.03 ms** *(`5.85 MB / 1,129 allocs`)* | Parity |
| **`BenchmarkDecodeThumbnail/14_beach_mountain.dds`** | 2.82 ms *(16 allocs)* | **2.70 ms** *(`5.86 MB / 16 allocs`)* | Parity (-4%) |
| **`BenchmarkDecodeThumbnail/18_mailboxes_krita_doc.kra`** | 0.86 ms | **0.882 ms** *(`318 KiB / 87 allocs`)* | Parity |
| **`BenchmarkDecodeThumbnail/01_layered_rgba.psd`** | 0.26 ms | **0.283 ms** *(`134 KiB / 47 allocs`)* | Parity |
| **`BenchmarkDecodeThumbnail/24_apple_iphone_se.dng` / `21_canon_eos_r6.cr3`** | 1.26 / 3.29 ms | **1.30 / 3.36 ms** | Parity (`22_nikon_d3.nef` `7.17 ms`) |
| **`BenchmarkFirstDrawable`** (`.dng` / `.cr3` / `.exr` / `.jpg`) | 3.42 / 8.11 / 5.28 / 55.91 ms *(`v1.1.3`)* | **3.86 / 8.18 / 5.68 / 53.94 ms** | `.jpg` **-3.5%**; others near parity |
| **`BenchmarkWICOrientDecode` (`-benchtime 3x`)** 24MP JPEG `o1/o3/o6/o8` | 95.8–97.8 ms / 138–142 MiB *(`v1.1.2`)* | **53.27 / 52.96 / 53.03 / 53.09 ms** *(`96.0–97.4 MiB`)* | **-45% time / -31% B/op** (12MP Gray `76.5 ms`, PNG `51.3 ms`, TIFF `56.5 ms`) |
| **`BenchmarkRenderEdited5K/ungraded`** (`-benchtime 750ms`) | 2.11 ms *(`v1.1.3`)* | **2.27 ms** *(`17.42 MB / 46 allocs`)* | Parity |
| **`BenchmarkRenderEdited5K/graded`** | 14.48–14.85 ms | **14.89 ms** *(`23.22 MB / 82 allocs`)* | Parity (expanded to 8-band HSL + 16 sliders) |
| **`BenchmarkEncodeClipboardPNG`** | 7.47–8.08 ms | **7.62 ms** *(`620 KiB / 60 allocs`)* | Parity |
| **`BenchmarkOpaqueExportMatte`** | 0.22–0.23 ms | **0.248 ms** *(`1.04 KiB / 37 allocs`)* | Parity |
| **`BenchmarkLosslessWebPExport` (640×480 `EncodeBytes(".webp")`)** | 1.89–2.04 ms *(VP8L, 1.51 MB)* | **5.24 ms** *(`1.00 MiB / 47 allocs`)* | Default Q=94 now encodes pure-Go lossy **VP8 (`EncodeWebPLossy`)** instead of VP8L (**-34% B/op**) |
| **`BenchmarkInspectorPalette`** | 364–371 µs *(9 allocs)* | **359.0 µs** *(`479 B / 9 allocs`)* | Parity (-2%) |
| **`BenchmarkHalveSharpRGBA`** (14-bit linear Lanczos-3) | 8.93 *(opaque)* / 39.51 ms *(alpha)* | **9.05 *(opaque)* / 38.15 ms *(alpha)*** | Parity (alpha -3.4%) |
| **`BenchmarkGalleryFilter`** (10,000 items: `""` / `im78旅`) | 142 / 447 µs *(`v1.1.0`)* | **179.0 / 489.6 µs** *(`1 / 4 allocs`)* | Composable query syntax, still `< 0.5 ms` |
| **`BenchmarkWorkspaceFrame/viewer`** | 35.4–35.9 µs *(51 allocs)* | **42.8 µs** *(`4.77 KiB / 63 allocs`)* | +19% (culling & pixel-loupe state hooks at `fac58e3`; culling removed before `v1.3.0`) |
| **`BenchmarkWorkspaceFrame/inspector`** | 129.3–130.5 µs *(85 allocs)* | **148.1 µs** *(`11.97 KiB / 116 allocs`)* | +14% (RGB Parade, GPS & EXIF editor controls) |
| **`BenchmarkWorkspaceFrame/adjust`** | 142.4–142.8 µs *(216 allocs)* | **170.3 µs** *(`17.97 KiB / 281 allocs`)* | +19% (8-band HSL, 16 sliders, presets, LUT, spot heal) |
| **`BenchmarkWorkspaceFrame/crop`** | 145.9–148.4 µs *(196 allocs)* | **155.2 µs** *(`13.10 KiB / 207 allocs`)* | +5% |
| **`BenchmarkWorkspaceFrame/annotate`** | 84.2–84.8 µs *(116 allocs)* | **91.5 µs** *(`9.81 KiB / 145 allocs`)* | +8% (12 tools incl. Spotlight & text alignment) |
| **`BenchmarkWorkspaceFrame/gallery`** | 34.0–35.3 µs *(40 allocs)* | **54.4 µs** *(`2.80 KiB / 76 allocs`)* | +55% (filter capsules, sort track, culling badges, multi-select bar at `fac58e3`; culling & multi-row gallery controls streamlined/removed before `v1.3.0`; well within 120Hz `8.33 ms` budget) |
| **`BenchmarkWorkspaceFrame/settings`** | 102.5–105 µs *(78 allocs)* | **137.6 µs** *(`2.91 KiB / 97 allocs`)* | +32% (82 shortcuts & secondary-key controls at `fac58e3`, streamlined to 72 primary shortcuts before `v1.3.0`; `< 0.14 ms`) |

### 4. Cross-Platform Binary & Optional Native DLL Sizes (`v1.3.0` pre-release `fac58e3`)

All 6 cross-platform targets built via `scripts/build.ps1` and verified well below the **30 MiB (`31,457,280`-byte)** release cap:

| Artifact | Target / Role | Exact Bytes | Size *(MiB)* | Headroom / vs `v1.2.0` |
|---|---|---:|---:|---|
| `aicsiy.exe` | Windows `amd64` | **21,708,800** | **20.70 MiB** | **9.30 MiB** below 30 MiB cap (+2.64 MiB / +14.6% vs `v1.2.0`) |
| `aicsiy-windows-arm64.exe` | Windows `arm64` | **19,146,240** | **18.26 MiB** | **11.74 MiB** below 30 MiB cap |
| `aicsiy-darwin-amd64` | macOS `amd64` | **26,235,968** | **25.02 MiB** | **4.98 MiB** below 30 MiB cap |
| `aicsiy-darwin-arm64` | macOS `arm64` | **23,616,882** | **22.52 MiB** | **7.48 MiB** below 30 MiB cap |
| `aicsiy-linux-amd64` | Linux `amd64` | **25,399,523** | **24.22 MiB** | **5.78 MiB** below 30 MiB cap |
| `aicsiy-linux-arm64` | Linux `arm64` | **22,675,683** | **21.63 MiB** | **8.37 MiB** below 30 MiB cap |
| `aicsiy-raw.dll` | Optional pure-Rust RAW engine (ABI v4) | **6,471,168** | **6.17 MiB** | **1.83 MiB** below 8 MiB DLL budget (+0.44 MiB / +7.8% vs `v1.2.0`) |
| `aicsiy-thumb.dll` | Optional pure-Rust Explorer thumbnail DLL | **4,873,216** | **4.65 MiB** | **3.35 MiB** below 8 MiB DLL budget (streaming + BC1–BC7/BC6H + RAW + Win10/LTSC conditional fallback) |

## v1.2.0 vs v1.1.6 RAW, Thumbnail, Grading, Color Accuracy & Size Benchmarks

Head-to-head comparison measured on the same Intel Core Ultra 9 285H (16 logical CPUs, 31.4 GiB RAM, Intel Arc 140T Laptop GPU, Windows 11 `10.0.26300`, Go `1.27.4`, `CGO_ENABLED=0`). `v1.2.0` adds the optional pure-Rust native DLLs (`aicsiy-raw.dll` ABI v3 with OS mmap, runtime `AVX2+FMA`, parallel SuperCCD 45°, DNG dual-illuminant calibration, Display P3 direct output & 16-bit source decoding; `aicsiy-thumb.dll` out-of-process Explorer thumbnails), embedded/mip thumbnail fast paths, ICC ISO 18619 BPC + 33³ tetrahedral 3D LUTs, linear-light 14-bit Lanczos-3 mipmaps & GPU Lanczos-16 downsampling, and broad grading/PNG/UI hot-path optimizations.

### 1. 9-Camera Full-Sensor RAW Development (`v1.1.6` WIC → Rust v1 → `v1.2.0` ABI v3)

| Camera RAW Sample | `v1.1.6` WIC *(ms)* | Rust v1 `05570a8` *(ms / B/op)* | `v1.2.0` ABI v3 `BenchmarkRAWDevelop` *(ms / B/op)* | Half-Size First Paint *(ms)* | Speedup vs WIC |
|---|---:|---:|---:|---:|---:|
| `20_canon_eos_1000d.cr2` | ~460 | 121.4 *(70.7 MB)* | **95.9 *(55.5 MB)*** | 129.0 *(full 111.3)* | **4.8×** |
| `21_canon_eos_r6.cr3` | ~660 | 183.3 *(126.4 MB)* | **150.5 *(108.1 MB)*** | 105.9 | **4.4×** |
| `22_nikon_d3.nef` | ~490 | 106.6 *(81.7 MB)* | **96.3 *(66.2 MB)*** | 66.3 | **5.1×** |
| `23_sony_alpha_a200.arw` | ~410 | 141.6 *(70.9 MB)* | **132.9 *(55.6 MB)*** | 112.5 | **3.1×** |
| `24_apple_iphone_se.dng` | ~480 | 62.6 *(82.4 MB)* | **47.3 *(66.8 MB)*** | 24.2 | **10.1×** |
| `25_fujifilm_finepix_s5200.raf` | ~260 | 194.8 *(42.4 MB)* | **50.9 *(28.5 MB)*** | 39.4 | **5.1×** *(3.8× vs v1)* |
| `26_olympus_e510.orf` | ~520 | 181.8 *(69.9 MB)* | **171.8 *(55.4 MB)*** | 151.5 | **3.0×** |
| `27_panasonic_lumix_lx7.rw2` | ~340 | 48.7 *(71.3 MB)* | **37.7 *(54.8 MB)*** | 18.2 | **9.0×** |
| `28_pentax_k200d.pef` | ~370 | 95.4 *(70.3 MB)* | **82.6 *(55.1 MB)*** | 60.5 | **4.5×** |

*`v1.1.6` WIC timings come from `TestRepositoryHighResFormatSamplesCompatibility` on the same host. `v1.2.0` `BenchmarkRAWDevelop` includes Go `Asset` construction, full 14-bit linear-light `PrepareDisplayLevels()` mipmaps, and DNG dual-illuminant calibration; pure Rust half-size timings come from `test_all_9_raw_samples_parity_and_speed`.*

### 2. In-App Thumbnail Decode (`BenchmarkDecodeThumbnail`: `05570a8` → `v1.2.0`)

| Sample | Baseline `05570a8` | `v1.2.0` Optimized | Δ |
|---|---:|---:|---:|
| `01_polar_lights_5k.jpg` | 2.50 ms | **0.83 ms** | **3.0× faster** |
| `02_mountain_wilderness.png` | 30.39 ms | **19.2–19.6 ms** | **1.55× faster** |
| `03_clouds_ocean_drone.webp` | 86.07 ms | **55.2–58.9 ms** | **1.5× faster** *(-66% ~ -91% B/op)* |
| `09_sea_of_clouds_peaks.avif` | 61.69 ms | **25.4–27.3 ms** | **2.3× faster** *(-93% B/op)* |
| `10_ocean_shore_waves.heic` | 107.53 ms | **94.6–95.4 ms** | **1.13× faster** *(-58% ~ -65% B/op)* |
| `12_forest_clearing_aerial.jxl` | 24.52 ms *(102.6 MB)* | **24.3 ms *(74.5 MB)*** | **-27% B/op** |
| `13_hdr_carrots_aswf.exr` | 27.09 ms *(175k allocs)* | **2.76 ms *(1.1k allocs)*** | **9.8× faster / -99% allocs** |
| `14_beach_mountain.dds` | 18.63 ms *(147k allocs)* | **2.82 ms *(16 allocs)*** | **6.6× faster / -99.99% allocs** |
| `18_mailboxes_krita_doc.kra` | 1.82 ms | **0.86 ms** | **2.1× faster** |
| `01_layered_rgba.psd` | 0.37 ms | **0.26 ms** | **1.4× faster** |
| `24_apple_iphone_se.dng` / `21_canon_eos_r6.cr3` | 1.59 / 3.35 ms | **1.26 / 3.29 ms** | Faster embedded extraction |

### 3. Grading, Export, Palette & 120Hz Workspace Frames (Pre-Opt Baseline → `v1.2.0`)

| Benchmark | Pre-Opt Baseline | `v1.2.0` | Δ |
|---|---:|---:|---:|
| `BenchmarkRenderEdited5K/graded` | 59.2 ms | **14.48–14.85 ms** | **4.0× faster (-75%)** |
| `BenchmarkEncodeClipboardPNG` | 55.4 ms *(1.18 MB)* | **7.47–8.08 ms *(0.28–0.38 MB / 52–54 allocs)*** | **7.1× faster / -70% B/op** |
| `BenchmarkOpaqueExportMatte` | 1.89 ms | **0.22–0.23 ms** | **8.4× faster** |
| `BenchmarkLosslessWebPExport` | 2.43 ms | **1.89–2.04 ms** | **-19% time** |
| `BenchmarkInspectorPalette` | 571 µs *(295.8 KB)* | **364–371 µs *(368–408 B / 9 allocs)*** | **-35% / -99.9% B/op** |
| `BenchmarkHalveSharpRGBA` *(14-bit linear Lanczos-3)* | — | **8.93 ms *(opaque)* / 39.51 ms *(alpha)*** *(18.7 MB/op)* | Energy-conserving linear light |
| `BenchmarkWorkspaceFrame/settings` | 2,070 µs *(58.6 KB / 1,740 allocs)* | **102.5–105 µs *(2.6 KB / 78 allocs)*** | **20× faster / -95.5% allocs** |
| `BenchmarkWorkspaceFrame/viewer` | 43.0 µs *(252 allocs)* | **35.4–35.9 µs *(51 allocs)*** | **-80% allocs** |
| `BenchmarkWorkspaceFrame/inspector` | 142.7 µs *(379 allocs)* | **129.3–130.5 µs *(85 allocs)*** | **-78% allocs** |
| `BenchmarkWorkspaceFrame/adjust` | 161.1 µs *(586 allocs)* | **142.4–142.8 µs *(216 allocs)*** | **-63% allocs** |
| `BenchmarkWorkspaceFrame/crop` | 159.5 µs *(466 allocs)* | **145.9–148.4 µs *(196 allocs)*** | **-58% allocs** |
| `BenchmarkWorkspaceFrame/annotate` | 94.4 µs *(321 allocs)* | **84.2–84.8 µs *(116 allocs)*** | **-64% allocs** |
| `BenchmarkWorkspaceFrame/gallery` | 35.9 µs *(59 allocs)* | **34.0–35.3 µs *(40 allocs)*** | **-32% allocs** |

### 4. RAW Colorimetric Accuracy Audit (`v1.2.0`, 16×16 CIE Lab / CIEDE2000, 9 RAWs)

| Comparison | Pre-Upgrade Baseline | `v1.2.0` ABI v3 | Highlights |
|---|---:|---:|---|
| **vs Windows WIC (avg `ΔE00` / `ΔE00(ab)`)** | 2.79 / 1.27 | **2.75 / 1.24** | Chromaticity well below JND ≈ 2.0; `\|ΔH\| = 2.2°`; highlight clipping **`0.0%`** vs WIC `1.3%` |
| **Per-camera chromaticity improvements** | 1000D `1.97 / 1.74` · R6 `2.50 / 1.08` · E-510 `2.63 / 0.93` · LX7 `2.87 / 0.75` | **1000D `1.80 / 1.42` · R6 `2.40 / 0.98` · E-510 `2.59 / 0.85` · LX7 `2.68 / 0.74`** | Exact McCamy CCT dual-illuminant solver + Bradford `D50→D65` + pre-demosaic WB |
| **vs Embedded Camera JPEG (`ΔE00` / `ΔE00(ab)`)** | 5.25 / 2.08 *(8 RAWs)* | **5.34 / 2.17** *(9 RAWs)* | Difference dominated by camera vendor Picture Styles (`R6` improved `6.10 → 5.86`) |
| **Half-Size vs Full-Size (`ΔE00`)** | 0.28 | **0.324** *(0.122–0.944)* | Seamless first-paint to full-res transition (1000D `0.370 → 0.212`) |

## v1.1.3 vs v1.1.2 Zero-Loss Memory Optimization Benchmarks

Head-to-head comparison of **v1.1.2 (`310955a`)** vs **v1.1.3** on the same Intel Core Ultra 9 285H (16 logical CPUs, 31.4 GiB RAM, Intel Arc 140T Laptop GPU, Windows 11 `10.0.26300`, Go `1.27.4`, `CGO_ENABLED=0`). `v1.1.3` embeds precompiled DEFLATE-compressed DXBC for all 5 app shaders + HDR resolve (`0` `d3dcompiler_47.dll` loads), adds Direct3D 11 `IDXGIDevice3::Trim()` + transient target release on idle/minimize, introduces two-stage `FitProxy` neighbor prefetch + single-active full-res `L0` (`DemoteToFitProxy`), keeps background RAW neighbors on their embedded JPEG preview, dynamically scales `ThumbStore` (`112 / 320 / 48`), and tightens defaults to `GOGC=75` / `GOMEMLIMIT=384 MiB` / `RingCache=192 MiB`.

### Live Windows Process Memory (`aicsiy.exe`, Isolated Portable Runs)

| Scenario (Fresh OS Process) | v1.1.2 (`310955a`) | v1.1.3 | Δ |
|---|---:|---:|---:|
| **Empty Window (5s idle)** `WorkingSet64` / `Private` | 148.0 / 128.9 MiB (`d3dcompiler=1`) | **144.9 / 127.0 MiB (`d3dcompiler=0`)** | **-2.1% / -1.5% · 0 `d3dcompiler_47.dll`** |
| **Single 5K JPEG (6s idle)** `WorkingSet64` / `Private` | 268.5 / 294.3 MiB | **220.5 / 246.2 MiB** | **-17.9% / -16.3%** (-48 MiB) |
| **28-Image Sample Folder (6s idle)** `WorkingSet64` / `Private` | 481.8 / 512.2 MiB | **316.8 / 348.7 MiB** | **-34.2% / -31.9%** (-165 MiB) |
| **28-Image Folder Minimized (3s)** `WorkingSet64` / `Private` | 463.6 / 493.9 MiB | **153.8 / 185.3 MiB** | **-66.8% / -62.5%** (-310 MiB) |
| **8× 24MP JPEG Folder Open (6s)** `WorkingSet64` / `Private` | 583.7 / 614.6 MiB | **296.8 / 329.6 MiB** | **-49.2% / -46.4%** (-287 MiB) |
| **8× 24MP JPEG Folder Minimized (3s)** `WorkingSet64` / `Private` | 560.3 / 591.1 MiB | **152.5 / 184.6 MiB** | **-72.8% / -68.8%** (-408 MiB) |
| **8× 24MP Live Keyboard Stepping (`0→7`)** Peak `WorkingSet64` / `Private` | 625.2 / 616.3 MiB | **386.3 / 378.6 MiB** | **-38.2% / -38.6%** |
| **8× 24MP Live Keyboard Stepping (`0→7`)** Idle `WorkingSet64` / `Private` | 601.9 / 592.9 MiB | **337.5 / 328.9 MiB** | **-43.9% / -44.5%** |
| **8× 24MP Live Keyboard Stepping (`0→7`)** Minimized `WorkingSet64` / `Private` | 602.1 / 593.1 MiB | **192.9 / 183.9 MiB** | **-68.0% / -69.0%** |

### 8× 24MP SDR JPEG Stepping (CPU `RingCache` & Real D3D11 Fit Rendering)

| Scenario & Metric | v1.1.2 (`310955a`) | v1.1.3 | Δ |
|---|---:|---:|---:|
| **CPU `RingCache`** Live Cache (Slots) | 368.24 MiB (3 slots) | **183.70 MiB (4 slots)** | **-50.1% (+1 cached slot)** |
| **CPU `RingCache`** Peak `HeapAlloc` / `HeapSys` | 673.77 / 785.50 MiB | **226.23 / 393.81 MiB** | **-66.4% / -49.9%** |
| **CPU `RingCache`** Peak `WorkingSet64` / `Private` | 821.29 / 813.20 MiB | **436.80 / 428.46 MiB** | **-46.8% / -47.3%** |
| **CPU `RingCache`** Steady Post-GC `WorkingSet64` / `HeapAlloc` | 437.89 / 371.49 MiB | **251.96 / 186.99 MiB** | **-42.5% / -49.7%** |
| **Real D3D11 (`1920×1080` Fit)** Peak `HeapAlloc` / `WorkingSet64` / `Private` | 698.30 / 937.27 / 925.37 MiB | **265.18 / 526.46 / 525.38 MiB** | **-62.0% / -43.8% / -43.2%** |
| **Real D3D11 (`1920×1080` Fit)** Idle `HeapAlloc` / `WorkingSet64` / `Private` | 369.56 / 551.07 / 538.54 MiB | **181.54 / 336.25 / 335.04 MiB** | **-50.9% / -39.0% / -37.8%** |
| **Real D3D11 (`1920×1080` Fit)** Close+Trim `WorkingSet64` / `Private` | 193.84 / 180.48 MiB | **166.89 / 165.19 MiB** | **-13.9% / -8.5%** |

### Zero Speed Loss & Zero Quality Loss Verification

| Metric | v1.1.2 (`310955a`) | v1.1.3 | Δ |
|---|---:|---:|---:|
| **Cold First-Run DXBC Shader Readiness (Empty Cache Dir)** | 1,664.52 ms (4 disk files) | **1.00 ms (0 disk writes, embedded DXBC)** | **1,664× faster** |
| **24MP Neighbor Prefetch (`Decode` vs `DecodeFitProxy` Fant)** | 47.26 ms / 140.20 MiB alloc / 122.75 MiB live | **30.41 ms / 15.72 MiB alloc / 13.16 MiB live** | **-35.7% time / -88.8% B/op / -89.3% RAM** |
| **`BenchmarkFirstDrawable`** (`.dng` / `.cr3` / `.exr` / `.jpg`) | 3.38 / 8.06 / 5.19 / 54.88 ms | **3.42 / 8.11 / 5.28 / 55.91 ms** | Parity (0 regression) |
| **`BenchmarkRenderEdited5K`** (`ungraded` / `graded`) | 2.09 / 58.58 ms | **2.11 / 57.11 ms** | Parity (0 regression) |
| **`BenchmarkWorkspaceFrame`** (`viewer` / `inspector` / `crop` / `gallery`) | 39.5 / 140.9 / 158.8 / 35.6 µs (239 / 366 / 466 / 59 allocs) | **40.1 / 138.8 / 153.8 / 34.8 µs (239 / 366 / 466 / 59 allocs)** | Parity (0 extra allocs) |
| **D3D11 Photo Canvas & Workspace Visual Parity** (19 × `2560×1600`) | Baseline | **0/255 photo canvas RGB error** (0 diff pixels across all 14 main/edit/settings/gallery shots) | **Zero quality loss** |

## v1.1.2 vs v1.1.1 Memory & Smoothness Benchmarks

Head-to-head comparison of **v1.1.1 (`be13b24`, identical Go code to tag `v1.1.1`)** vs **v1.1.2 (`a8a25a3`)** on the same Intel Core Ultra 9 285H (16 logical CPUs, 31.4 GiB RAM, Intel Arc 140T / RTX 5060 Laptop GPU, Windows 11 `10.0.26300`, Go `1.27.4`, `CGO_ENABLED=0`). Each memory scenario ran in a fresh OS process using each release's production GC and cache defaults (`v1.1.1`: `GOGC=200`, `GOMEMLIMIT=1536 MiB`, `RingCache=960 MiB`, 7-slot prefetch; `v1.1.2`: `GOGC=100`, `GOMEMLIMIT=768 MiB`, `RingCache=384 MiB`, 4-slot prefetch). D3D11 tests ran against a real hidden Win32 Direct3D 11 composed renderer (`-modfile build/go.hdr.mod`). Micro-benchmarks report medians across 3–5 serial runs.

### Memory & GPU VRAM Efficiency

| Scenario & Metric | v1.1.1 (`be13b24`) | v1.1.2 (`a8a25a3`) | Δ |
|---|---:|---:|---:|
| **8× 24MP SDR JPEGs (CPU `RingCache`)** Live Cache (Slots) | 846.09 MiB (7) | 368.24 MiB (3) | **-56.5%** |
| **8× 24MP SDR JPEGs (CPU `RingCache`)** Peak `HeapAlloc` / `HeapSys` | 1,447.26 / 1,576.12 MiB | 697.66 / 837.12 MiB | **-51.8% / -46.9%** |
| **8× 24MP SDR JPEGs (CPU `RingCache`)** Peak `WorkingSet64` / `Private` | 1,583.38 / 1,582.91 MiB | 814.86 / 813.27 MiB | **-48.5% / -48.6%** |
| **8× 24MP SDR JPEGs (CPU `RingCache`)** Steady Post-GC `WorkingSet64` | 910.90 MiB | 431.24 MiB | **-52.7%** |
| **8× 24MP SDR JPEGs (Real D3D11)** Peak / Idle Go `HeapAlloc` | 1,448.15 / 850.18 MiB | 458.25 / 189.13 MiB | **-68.4% / -77.8%** |
| **8× 24MP SDR JPEGs (Real D3D11)** Peak / Idle `WorkingSet64` | 3,038.37 / 2,463.36 MiB | 2,190.74 / 1,799.50 MiB | **-27.9% / -26.9%** |
| **8× 24MP SDR JPEGs (Real D3D11)** Idle Live `r.images` (VRAM) | 8 tex (732.42 MiB) | 2 tex (183.11 MiB) | **-75.0%** |
| **8× 24MP SDR JPEGs (Real D3D11)** Close+Idle `r.images` / Go Heap | 8 tex (732.42 MiB) / 95.38 MiB | **0 tex (0.00 MiB)** / 3.79 MiB | **-100% / -96.0%** |
| **24MP 16-bit SDR PNG (`wideSource` drop)** Single Asset Retained Heap | 304.08 MiB | 122.87 MiB | **-59.6%** (-181.2 MiB/img) |
| **5× 24MP 16-bit SDR PNGs** Peak `HeapAlloc` / `HeapSys` / `WorkingSet64` | 1,231.60 / 2,113.47 / 1,606.66 MiB | 704.15 / 946.06 / 813.43 MiB | **-42.8% / -55.2% / -49.4%** |
| **12MP OpenEXR (`RGBA16F`)** Frame-1 Upload Go Heap (Pre → Post) | 327.39 → 327.46 MiB (0 freed) | 322.03 → 184.76 MiB (**137.3 MiB freed**) | **-43.6%** post-upload |
| **12MP 16-bit HDR PQ PNG (`RGBA16U`)** Frame-1 Upload Go Heap (Pre → Post) | 272.96 → 273.03 MiB (0 freed) | 260.45 → 168.96 MiB (**91.5 MiB freed**) | **-38.1%** post-upload |
| **3× 12MP OpenEXR Browse (Real D3D11)** Peak / Steady Go `HeapAlloc` | 1,172.65 / 658.16 MiB | 667.07 / 234.21 MiB | **-43.1% / -64.4%** |
| **3× 12MP OpenEXR Browse (Real D3D11)** Live `r.images` / Close+Idle | 3 tex (274.66 MiB) / 3 tex leaked | 1 tex (91.55 MiB) / **0 tex (0.00 MiB)** | **-66.7% / -100%** |
| **60-Frame 720p Animated GIF** `EstimatedBytes()` vs Actual Heap | 11.31 vs 60.62 MiB (18.7% acc.) | 64.05 vs 60.63 MiB (**105.6% acc.**) | Accurate budget tracking |
| **30-Frame 720p Animated WebP** `AnimDecoder.Next()` Allocs/Frame | 7.04 MiB/op (22 allocs) | 3.52 MiB/op (18 allocs) | **-50.0% B/op / -18.2% allocs** |

*Process `WorkingSet64` under D3D11 includes WDDM/GPU user-mode driver pools retained by Windows until memory pressure or device release; live D3D11 texture objects in `r.images` drop immediately to **0** via `Dispose()` + `Idle()` drain.*

### Decode Speed & UI Smoothness

| Operation | v1.1.1 (`be13b24`) | v1.1.2 (`a8a25a3`) | Δ |
|---|---:|---:|---:|
| **24MP Portrait JPEG (EXIF orient 6, WIC)** | 112.55 ms / 228.17 MiB | **97.75 ms / 139.58 MiB** | **-13.1% time / -38.8% B/op** |
| **24MP Portrait JPEG (EXIF orient 8, WIC)** | 116.73 ms / 228.17 MiB | **95.81 ms / 138.48 MiB** | **-17.9% time / -39.3% B/op** |
| **24MP Flipped JPEG (EXIF orient 3, WIC)** | 106.97 ms / 229.99 MiB | **97.16 ms / 141.77 MiB** | **-9.2% time / -38.4% B/op** |
| **12MP Grayscale JPEG (EXIF orient 6, WIC)** | 93.40 ms / 111.48 MiB | **84.93 ms / 70.62 MiB** | **-9.1% time / -36.6% B/op** |
| **12MP TIFF (EXIF orient 6, WIC)** | 97.71 ms / 155.87 MiB | **87.83 ms / 115.31 MiB** | **-10.1% time / -26.0% B/op** |
| **`radiance.ConvertChromaticities` (12MP)** | 134.50 ms | **5.01 ms** | **-96.3% (26.8× faster)** |
| **`BenchmarkFirstDrawable/.exr`** | 6.37 ms | **3.97 ms** | **-37.6%** |
| **`DisplayBitmap(8)+(16)` zoom-out `<800px` (24MP, UI thread)** | 1,632.5 µs (1.63 ms) / 3,202 KiB | **<0.5 µs (0.00 ms) / 0 KiB** | **-100% UI stall** |
| **200 Mouse-Moves Over Visible UI** (`windowHost` semantics) | 200 rebuilds / 10.57 ms / 1.51 MiB (57.2k allocs) | **0 rebuilds** *(1 idle check/2.2s)* / **0.084 ms** / **1 B (0 allocs)** | **-99.2% CPU (125× faster)** |
| **Gallery Open (120 items, `1200×780`)** Frame-1 Loads / Build | 120 thumbs / 4.146 ms | **36 thumbs / 2.648 ms** | **-70.0% loads / -36.1% build** |
| **Gallery Steady Frame (120 items)** | 291.5 µs / 61.1 KB / 1,089 allocs | **151.0 µs / 19.5 KB / 363 allocs** | **-48.2% time / -68.0% B/op** |
| **Histogram ALL-Mode (128-bin real photo)** Plot Ops / D3D11 GPU | 635 ops (629 fills) / 205.52 µs | **14 ops (3 fills + paths) / 134.11 µs** | **-97.8% ops / -34.7% GPU** |
| **Archive ZIP EXIF (`cache.ReadEXIF`, 10× 9.2 MiB JPEGs)** | 6.705 ms / 20.50 MiB / 91 allocs | **0.194 ms / 258.5 KiB / 46 allocs** | **-97.1% (34.5× faster) / -98.8% B/op** |
| **`imgmeta.Read` (`*os.File`) — JPEG 24MP / CR3 RAW / HEIC** | 7 / 44 / 22 syscalls (7.08 / 32.48 / 15.16 µs) | **2 / 4 / 2 syscalls** (**3.08 / 7.01 / 2.60 µs**) | **-71% ~ -91% I/O / 2.3× ~ 5.8× faster** |

## Historical Baseline (`91c0a04` → `v1.1.0`)

The sections below preserve the original `91c0a04` baseline verification on the same Intel Core Ultra 9 285H with Go 1.27.4, `CGO_ENABLED=0`, 16 Go logical processors, and identical test inputs and shaders. Packages ran serially (`-p 1`), alternating build order across 5 runs. The tables below report medians; allocation counts come from Go's `-benchmem`. Close timings should be interpreted alongside normal host variance.

## Opening, Browsing & Export

| Operation | Baseline ms | Current ms | Baseline B/op | Current B/op |
|---|---:|---:|---:|---:|
| 24 MP YCbCr image to 512 px preview | 15.483 | 2.884 | 720,976 | 721,680 |
| 5278×3519 NRGBA image to preview | 0.815 | 0.804 | 721,714 | 721,679 |
| 5278×3519 RGBA halve | 4.795 | 4.019 | 18,583,678 | 18,583,363 |
| iPhone SE DNG first drawable image | 3.946 | 3.755 | 4,833,141 | 4,818,686 |
| EOS R6 CR3 first drawable image | 8.457 | 7.986 | 12,492,729 | 12,483,381 |
| OpenEXR first drawable image | 7.701 | 6.884 | 11,240,182 | 11,126,469 |
| 5K JPEG first drawable image | 61.418 | 59.374 | 111,145,298 | 111,035,288 |
| 1920×1080 NRGBA animation snapshot | 2.797 | 0.749 | 8,299,803 | 1,061 |
| Gallery open with 10,000 results | 0.567 | 0.142 | 1,834,788 | 401,416 |
| Gallery filter `im78旅` across 10,000 filenames | 1.580 | 0.447 | 280,704 | 40,704 |
| Inspector 5-swatch palette from 128×96 thumb | 0.917 | 0.561 | 549,962 | 295,826 |
| 2560×1700 90° rotation export | 3.644 | 2.679 | 17,415,413 | 17,415,150 |
| Same-size rotate, exposure, warmth, clarity, sharpen & vignette | 70.574 | 62.149 | 17,415,400 | 17,415,246 |
| Same-size clipboard PNG encode | 80.690 | 49.953 | 1,186,587 | 1,185,534 |
| Same-size opaque JPEG/BMP matte flattening | 2.540 | 1.513 | 17,409,337 | 64 |
| 640×480 lossless WebP export | 2.115 | 2.086 | 1,567,371 | 1,510,054 |

First-image benchmarks include file read, decode, and `DisplayBitmap(3)`; RAW uses the embedded preview. Matte flattening measures only pre-encode pixel preparation. RGBA preview reuses column indices, avoiding `outWidth × samplesPerAxis × sizeof(int)` allocations. YCbCr preview partitions identical sampling across row stripes (~704 bytes extra per call). Animation reuses the destination frame, rotation reads source rows in 32-row bands, opaque images share read-only pixels with encoders, and lossless WebP forwards encoded output directly. Palette extraction preallocates by sample count, and gallery search folds the query pattern once per lookup.

On platforms without a full-sensor RAW decoder, opening RAW files extracts embedded JPEGs via a seekable stream when file indexing is available, avoiding whole-file allocations (e.g. 11,205,206 bytes for the repository EOS R6 CR3) while falling back to scanning when needed.

## Seven Workspaces

`BenchmarkWorkspaceFrame` drives a 1280×800 headless MyGo UI with the same 640×480 PNG and warmed layout. It measures application UI update cost; display refresh, GPU presentation, and input-to-photon latency should be measured on target hardware.

| Workspace | Baseline µs | Current µs | Baseline allocs/op | Current allocs/op |
|---|---:|---:|---:|---:|
| Viewer | 41.2 | 28.8 | 357 | 213 |
| Inspector | 169.7 | 129.7 | 932 | 313 |
| Adjust | 194.7 | 142.7 | 1,255 | 493 |
| Crop | 232.6 | 172.1 | 1,332 | 525 |
| Annotate | 116.6 | 80.6 | 811 | 299 |
| Gallery | 69.7 | 49.9 | 383 | 112 |
| Settings | 116.3 | 85.2 | 647 | 139 |

## Visual Equivalence, Binary Size & Platform Coverage

On an Intel Arc 140T using Direct3D 11 and each revision's release flags, Pure Canvas and all seven workspaces in English and Simplified Chinese were rendered (15 screenshots of 2560×1600 per set; 61,440,000 pixels compared). Differing RGB pixels: **0**, max per-channel absolute error: **0/255**. Windows runtime-shader, precompiled-shader, HDR pipeline, and all 28 format-family decode/thumbnail tests pass.

| Executable | amd64 bytes | arm64 bytes |
|---|---:|---:|
| Windows (`v1.4.0`, final) | 22,147,072 *(21.12 MiB)* | 19,559,936 *(18.65 MiB)* |
| macOS (`v1.4.0`, final) | 26,550,592 *(25.32 MiB)* | 23,913,330 *(22.81 MiB)* |
| Linux (`v1.4.0`, final) | 25,698,531 *(24.51 MiB)* | 23,003,363 *(21.94 MiB)* |
| Windows (`d337f13`, perf bench baseline) | 22,018,560 *(21.00 MiB)* | — |
| Windows (`v1.3.2`, `ec2fee7`) | 21,859,840 *(20.85 MiB)* | — |
| Windows (`v1.3.0` pre-release, `fac58e3`) | 21,708,800 *(20.70 MiB)* | 19,146,240 *(18.26 MiB)* |
| macOS (`v1.3.0` pre-release, `fac58e3`) | 26,235,968 *(25.02 MiB)* | 23,616,882 *(22.52 MiB)* |
| Linux (`v1.3.0` pre-release, `fac58e3`) | 25,399,523 *(24.22 MiB)* | 22,675,683 *(21.63 MiB)* |
| Windows (`v1.2.0`) | 18,944,512 *(18.07 MiB)* | — |
| Windows (`v1.1.6`) | 18,524,672 *(17.67 MiB)* | — |
| Windows (`v1.1.5`) | 18,514,432 *(17.66 MiB)* | — |
| Windows (`v1.1.4`) | 18,333,184 *(17.48 MiB)* | — |
| Windows (`v1.1.3`) | 18,048,512 *(17.21 MiB)* | — |
| Windows (`v1.1.2`, `a8a25a3`) | 17,946,112 *(17.11 MiB)* | — |
| Windows (`v1.1.1`, `be13b24`) | 17,785,856 *(16.96 MiB)* | — |
| Windows (`v1.1.0` cross-platform reference) | 17,199,616 | 15,087,616 |
| macOS (`v1.1.0` cross-platform reference) | 22,436,928 | 20,167,826 |
| Linux (`v1.1.0` cross-platform reference) | 21,627,107 | 19,267,811 |

Windows x64 grew by **+287,232 bytes (+1.31%)** from `v1.3.2` (`ec2fee7`, `20.85 MiB`) to `v1.4.0` (`21.12 MiB`; `+158,720 B` / `+0.73%` at `d337f13` perf-bench baseline plus `+128,512 B` for `zh-Hant`/`ja` UI catalogs, Settings dropdowns, and adaptive layout sizing), and **+419,840 bytes (+2.27%)** historically from `v1.1.6` (`17.67 MiB`) to `v1.2.0` (`18.07 MiB`, adding ABI v3 wide-gamut/16-bit RAW wiring, cloud-placeholder thumbnails, Explorer thumbnail management, ISO 18619 BPC / 33³ tetrahedral ICC, and linear-light mipmaps/GPU downscaling). Optional pure-Rust native DLLs remain well under the 8 MiB DLL budget: currently **`aicsiy-raw.dll` = 6,471,168 bytes (6.17 MiB, ABI v4)** and **`aicsiy-thumb.dll` = 4,873,216 bytes (4.65 MiB)** (historically at `v1.2.0` ABI v3: `6,004,736 bytes / 5.73 MiB` and `3,869,184 bytes / 3.69 MiB`), both verified with OS/UCRT-only PE imports. Build scripts enforce a **31,457,280-byte (30 MiB)** cap per executable, and packaging checks archives and installers as well.

All six build targets were verified on Windows, and macOS arm64 / Linux amd64 test binaries cross-compile cleanly. Repository CI runs native macOS and Linux test suites plus a real Linux window-open smoke test; pixel diffs run on Windows. macOS and Linux now include zero-CGO desktop integrations (display ICC, wallpaper enumeration/setting, CUPS `lp` printing, Apple Vision / `tesseract` OCR, `kqueue` / `inotify` watching, Unix-socket single instance, `.desktop` / `.app` integration, and optional `libaicsiy_raw.{dylib,so}`); D3D11 FP16 HDR output, WIC decoding, and Explorer `aicsiy-thumb.dll` shell thumbnails remain Windows-specific.

## Reproducing

Run in PowerShell from the repository root (`-p 1` avoids cross-package CPU contention). For rotation alone use `-bench 'BenchmarkRenderEdited5K/ungraded' -benchtime 750ms`; use `350ms` for the remaining entries.

```powershell
$env:CGO_ENABLED = '0'
go run ./scripts/patch_mygo.go
$tags = 'mygo_nowebview,mygo_noinspector,mygo_nodownload,aicsiy_precompiled_shaders'
go test -p 1 "-modfile=build/go.hdr.mod" -mod=readonly -tags $tags -run '^$' -bench . -benchmem -benchtime 350ms -count 5 ./internal/app ./internal/cache ./internal/decoder ./internal/editor ./internal/radiance ./internal/ui
go test "-modfile=build/go.hdr.mod" -mod=readonly -run '^$' -bench 'BenchmarkWICOrientDecode' -benchmem -benchtime 3x ./internal/decoder
go test "-modfile=build/go.hdr.mod" -mod=readonly -count=1 ./...
go test "-modfile=build/go.hdr.mod" -mod=readonly -tags "$tags,aicsiy_hdrtest" -count=1 ./...
go run "-modfile=build/go.hdr.mod" -mod=readonly -tags $tags ./scripts/gen_screenshots.go -out build/visual-check
```

To re-measure the historical `91c0a04` baseline, use the same benchmark files (`playlist_test.go`, `palette_test.go`, `open_bench_test.go`, `export_test.go`, `perf_bench_test.go`, and the helpers they call in `ui/root_test.go`) in a separate checkout, compile each test binary with that revision's `scripts/build.ps1` `-gcflags`, and alternate runs per package directory. On macOS and Linux, use `mygo_nowebview,mygo_noinspector,mygo_nodownload` with the standard `go.mod`. See [Development Guide](DEVELOPMENT.md) for reproducible builds and binary size checks.

---

[← Architecture & Development](DEVELOPMENT.md) · [Back to README](../README.md) · [Changelog →](../CHANGELOG.md)
