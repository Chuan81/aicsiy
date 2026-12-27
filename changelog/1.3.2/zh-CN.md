[English](en-US.md) | **简体中文**

# 1.3.2 - 2026-12-27

本版本在右上角新增一键**窗口置顶（`P`）**按钮并恢复所有置顶入口的本地化提示，修复图库末行不满与选中粗边框导致的卡片列错位，显著降低冷启动延迟与大图启动 CPU 峰值（不妥协显示速度），并改进 Linux AppImage 命名与系统语言检测（详见[使用手册](../../docs/GUIDE.zh-CN.md)与[开发指南](../../docs/DEVELOPMENT.zh-CN.md)）。

## 新增

- **右上角一键置顶按钮（`P`）**：在欢迎页、看图、图库、快编与设置全部模式下，于顶栏右上角（设置按钮右侧、窗口控制按钮左侧 / macOS 贴右）常驻一键置顶图钉按钮，支持未置顶轮廓与已置顶实心强调色高亮两种状态（`IconPin` / `IconPinFilled`）、动态快捷键双语提示、零亚克力常驻底栏以及 `640–1280px` 窄窗无重叠布局。

## 变更

- **启动速度与大图启动 CPU 峰值优化**：
  - **单次读盘解码与流式 `FitProxy`**：新增单次读盘的 `DecodeForDisplay` 消除 `FitProxy` 未命中时的重复读写与解码；在打开 WIC/ICC/EXIF 前先做轻量 header 尺寸校验；为静态大图（`>4.5 MP`）PNG 与 WebP 启用流式条带缩放 `copyAndDownsampleWICFitRGBA`（复用 `<=6 MiB` 条带缓冲，避免百兆级全尺寸 RGBA 瞬时分配）。
  - **降低线程争用与按需初始化**：WIC COM 线程池由急切拉起 6 线程改为按需懒启动（冷启动 1 线程，上限 4）；限制行并行像素工作线程上限（`<=6` 并设像素阈值）；`Asset.DisplayBitmap` 的 `FitProxy` 子 Mipmap 改为严格按需构建；目录与显示器变更监听改为异步启动；防止胶片栏对 `RingCache` 正在加载的本地非 RAW 邻图重复盘解码。
  - **实测对比（16 线程 Windows）**：24 MP PNG 10 图目录（关闭胶片栏）稳定期总 CPU 从 `1.125–1.156s` 降至 **`266ms`**（**降低约 4.3×**），缓存内存从 `147.7 MB` 降至 **`23.9 MB`**（**降低 6.2×**），耗时同步略快（`216–232ms` → `205–212ms`）；24 MP JPEG 稳定期 CPU 从 `156–203ms` 降至 **`63–78ms`**（**降低约 2.5×**）；`<=4.5 MP` HEIC 的 `FitProxy` 未命中开销从 `24–26ms` 降至 **`1ms`**。
- **Linux AppImage 命名与桌面元数据规范化**：AppImage 产物改为 `Aicsiy-v1.3.2-x86_64.AppImage` 与 `Aicsiy-v1.3.2-aarch64.AppImage`（移除冗余的 `linux` 字段），并将 `.desktop` 中的 `Name=` 改为 `Aicsiy` 以符合 AppImageHub 规范（保留 `Exec=aicsiy %U`、`Icon=aicsiy`、`StartupWMClass=aicsiy`）。

## 修复

- **图库末行卡片与选中边框错位**：为每个图库卡片外层包一层无内边距/无边框的等宽 flex 槽位（`gslot-*`），与末行补位空槽保持一致，消除 `Grow(1).Basis(0)` 在末行不满时因 `padding + border` 计入基准宽度导致的向右逐列漂移；按边框宽度动态补偿内边距，使常规（`1px`）、当前（`1.5px`）和多选（`2px`）卡片外框与内缩完全一致，并在 `KeyHome` 回到顶部时保留完整 `topPad`。
- **置顶提示缺失**：新增统一的 `AppUI.togglePin` 辅助函数，将顶栏按钮、`P` 快捷键、欢迎页与舞台右键菜单、命令面板（`cmd-pin`）及设置页开关全部汇流，切换置顶状态时立即刷新顶栏状态并弹出本地化 HUD 提示。
- **Linux POSIX 语言检测与空画布英文提示**：新增 `resolveOSPreferredLanguages`，在 Linux 下按 `LC_ALL` / `LC_MESSAGES` / `LANG` / `LANGUAGE` 顺序回退解析（`C` / `C.UTF-8` / `POSIX` 及无 locale 环境默认英文），并在保持极简空画布外观不变的前提下微调英文提示文案（`"Drop a photo here, or press Ctrl+O to open"`）。

## 维护

- **测试与基准**：补充图库多列数/密度/选中边框对齐回归测试、右上角置顶按钮点击/高亮态/提示/窄窗测试、Linux POSIX 语言解析与无 `linux` 字样 AppImage 更新匹配测试，以及单次读盘 `DecodeForDisplay` 与启动 CPU 基准。
- **体积与截图**：Windows x64 `aicsiy.exe` 为 **`20.85 MiB`**（`21,859,840` 字节，低于 30 MiB 上限），`aicsiy-raw.dll` 为 **`6.17 MiB`**，`aicsiy-thumb.dll` 为 **`4.65 MiB`**；刷新全部 21 张实机 GPU 渲染截图。
