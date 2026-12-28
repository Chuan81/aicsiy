[English](en-US.md) | **简体中文**

# Unreleased

本未发布更新新增可选的**低资源模式**，在不损失常规模式速度与画质的前提下全面加速常用解码与界面热点路径，引入按字节计量的缩略图缓存上限与图库进出边沿裁剪，并接入系统原生最小化 / 隐藏 / 恢复钩子以在后台暂停非必要工作并深度回收资源（详见[使用手册](../../docs/GUIDE.zh-CN.md#低资源模式)、[开发指南](../../docs/DEVELOPMENT.zh-CN.md)与[性能复测](../../docs/PERFORMANCE.zh-CN.md)）。

## 新增

- **新增繁体中文（`zh-Hant`）与日语（`ja`）界面支持**：在 `简体中文` 与 `English` 之外补齐地道台湾繁体中文（`繁體中文`）与日语（`日本語`）运行时词典，支持系统语言自动识别（`zh-Hant`/`zh-TW`/`zh-HK`/`zh-MO` → `zh-Hant`、`ja*` → `ja`）、`settings.json` 别名规范化、设置页 5 项自适应换行语言选择器、右键菜单 4 语言子菜单、命令面板直达切语言与多语种检索词、本地化原生对话框/菜单/Jump List、Inno Setup 7.1.1 安装器语言以及 macOS `CFBundleLocalizations`（`en`、`zh_CN`、`zh_TW`、`ja`）。
- **低资源模式**（`设置 → 通用 → 应用与窗口 → 低资源模式`，默认关闭，`settings.json` 中为 `low_resource_mode`）：
  - 动态下调 Go `GOMEMLIMIT`（`384 → 224 MiB`，尊重用户手动设置的 `GOMEMLIMIT` 环境变量），将 `RingCache` 减半（`192 → 96 MiB`），主解码并发收敛为 `1` 路（常规 `2` 路）并改为单向 1 张预读，将大图适应窗口预览边长上限设为 `1920px`，并收紧 `ThumbStore` 上限（默认 `48 / 16 MiB`、图库 `96 / 24 MiB`、后台隐藏 `16 / 8 MiB`；并发 `≤ 2`；跳过图库屏外预解码行）。
  - 最小化或隐藏窗口时将当前 `1:1` 原图降为适应窗口预览，恢复窗口后自动升回全分辨率。
  - 界面外观、ICC / HDR 色彩管理以及稳定显示、放大、编辑与导出画质完全不变；仅在快速翻看 `>1920px` 大图时增加短暂稳定等待（单步 `120 ms` / 连翻 `150 ms`）后再升级为全分辨率。

## 变更

- **双模式通用的无损解码加速（像素严格一致）**：
  - 将 24 位 WIC 行后向逐字节展开替换为零池化、4 像素展开的 `expandWIC24Rows`，消除瞬时条带池内存开销并保留分条取消检查。
  - 新增 8bpp 灰度图直出 WIC 条带解码路径（`copyWIC8GrayStripToRGBAOriented`），完整支持 `1–8` 方向、重叠 `CopyPixels` 与逐条带取消。
  - 为 `copyAndDownsampleWICFitRGBA` 与 `copyAndDownsampleWICThumbStriped` 引入 16 位通道 SWAR 累加与精确移位/倒数除法（同时移除 `ThumbStriped` 全图 `dw*dh*4` 的 `uint32` 累加缓冲）。
  - 为 `halveSharpRGBAWithMode` 加入按需初始化的 128 KiB Lanczos-3 `alphaPremulLin14` LUT、精确倒数表与展开的不透明通道循环；为 `MakePreview` 新增整数 `*image.YCbCr` 快速路径，并行化 `upsampleEXRPlane`，并消除预读流程中的重复 `image.DecodeConfig`。
- **缓存、调度与界面响应性**：
  - `RingCache` 新增解码前 LRU 邻图预逐出、紧急原图升级内联执行、`Clear()` 时重置 `estBytesAvg` 以及 `TrimToIdle`。
  - `ThumbStore` 新增按字节计量的 LRU 上限（`SetMaxBytes`：常规 `32 / 64 / 12 MiB`，低资源 `16 / 24 / 8 MiB`），并对极高分配格式（`.jxl`、`.psd`、`.exr`、`.kra`、RAW、压缩包）在常规模式下也限制为单路串行解码。
  - 将 `thumbCapGallery` 由 `320` 调优至 `144`（仍高于 `galleryPageSize=120`），图库快速滚动时使用 `48 ms` 稳定期仅绘命中缓存，并将图库进出裁剪改为边沿触发以覆盖所有开关入口。
  - 接入原生 `OnMinimize` / `OnHide` / `OnRestore` / `OnShow` 事件钩子，后台隐藏时暂停显示器色彩轮询、`DirWatcher` 兜底轮询与 EXIF 拍摄时间扫描，取消在途 `MetaStore` 任务并同步触发 GPU/缓存深度回收（保留激活态标尺端点）。
  - 新增空闲与退出工作区后的 GPU 纹理回收，统一 `exitCompareCleanup()`、`OnExitQuickEdit` 缓存释放与窗口关闭时的 `ReleaseResources()`（清理 `editExtraMap` 与 `wave2bStates`），批处理最近打开记录写入，切图连翻期间延后照片信息栏与直方图重算，并优化闭合态历史计数 `historyEditCount()`、ASCII 快速路径 `Playlist.FilterWithKind` 与 O(1) 零分配 `ShortcutAliasesFor`。

## 修复

- **双图对比焦点优先级反转**：非焦点对比槽位不再绕过切图稳定等待抢占焦点槽位的解码带宽。
- **跨目录陈旧缓存残留**：切换文件夹或压缩包时清理 `State.pageDims` 与 `Playlist` 派生缓存（`filterCache`、`pathIndex`、`animatedPaths`、`dims`），同目录刷新不受影响。
- **信息栏与直方图状态滞后**：补齐对比/压缩包/加载状态切换时的信息栏规格缓存键，并收紧调色直方图与分量波的等价判定及拖拽节流。

## 维护

- **测试**：新增针对性回归与单元测试（`gallery_thumbs_test.go`、`inspector_histogram_test.go`、`phase2_lifecycle_test.go`、`recent_batch_test.go`、`thumbs_scheduler_test.go`、`prefetch_test.go` 及 `TestExpandWIC24RowsParity`、`TestFastIntMathExactParity`）。
- **体积（Windows x64 发行剥离）**：`aicsiy.exe` 为 **`21.00 MiB`**（`22,018,560` 字节；较 `v1.3.2` 的 `20.85 MiB` / `21,859,840` 字节仅 `+0.15 MiB` / `+0.73%`，远低于 30 MiB 上限）；可选 `aicsiy-raw.dll` 为 **`6.17 MiB`**、`aicsiy-thumb.dll` 为 **`4.65 MiB`**。
