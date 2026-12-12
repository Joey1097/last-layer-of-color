# Last Layer of Color · 最后一层色彩

> 68 秒 1080p60 拟 Galgame 概念短片渲染工程 — 用纯 Go + [MyGo Render](https://github.com/egoist/mygo) (Metal GPU) 将尘封存档、渐进褪色的水彩世界与 Meta 碎裂抉择实时合成为电影级成片。

<p align="center">
  <img src="assets/keyframes/shot01_classroom_rin_v02.png" alt="M1 教室回眸" width="32%" />
  <img src="assets/keyframes/shot07_last_touch_v02.png" alt="M6 逆光触碰" width="32%" />
  <img src="assets/keyframes/shot08_final_space_v01.png" alt="M7 纯白归零" width="32%" />
</p>

## 成片预览

仓库已附带 68 秒网页压缩版成片（1080p60 H.264 + AAC 48kHz，30 MB）：

- 直接查看 / 下载：[output/last_layer_of_color_web.mp4](output/last_layer_of_color_web.mp4)

## 设计理念

- **视觉演进弧线**：全片以「**实机 Galgame 对话框 → UI 腐坏剥落 → Meta 全息双选四连拒绝碎裂 → 2.35:1 宽银幕纯电影告别 → 归零留白**」推进，所有 UI、终端读档、裂纹与 96 片碎屑均由 Go 原生矢量实时绘制，零静图贴片接缝。
- **M5 四连挣扎高潮**：当光标试图点击「留在这里」时，经历 4 次递进拒绝（阻尼横震、按压回弹、3→7→13 道冰白裂纹、文字缺损、暗底终端报警 `> ERROR: RENDER_LAYER_INSUFFICIENT` → `> CANNOT_KEEP // 01 / 256`），最终整框粉碎，光标空悬片刻后沉重移向「好好道别」。
- **声音管线**：使用 **Doubao-Seed-Audio-1.5** 制作 6 句 Rin 日语干声配音、视频画面参考配乐（Felt Piano / Cello / Foley）与 4 段 M5 拒绝/碎裂干声，并在 MyGo Render 中按帧级时间戳动态包络混音。

## 九幕时间表（68.0s / 4080 帧 @ 60fps）

| 幕次 | 时间区间 | 镜头与叙事焦点 | 语音 / 声音锚点 |
| :--- | :--- | :--- | :--- |
| **M0** | `00.0s – 04.5s` | 黑板系统读档终端（`01 / 256 [CRITICAL]`） | 环境静场起势 |
| **M1** | `04.5s – 13.5s` | 推门入场 → 教室夕阳回眸（拟 Galgame 对话框） | `voice_01` (`08.00s`) |
| **M2** | `13.5s – 22.0s` | 俯拍旧照 → 手持褪色合影 + CG 图鉴角标 | `voice_02` (`15.00s`) |
| **M3** | `22.0s – 31.8s` | 教室白蚀 → 首次水彩消融点题（发梢朱红） | `voice_03` (`23.60s`) |
| **M4** | `31.8s – 38.8s` | 走廊剥落 → 线稿伸手，对话框开始碎裂剥离 | `voice_04` (`33.30s`) |
| **M5** | `38.8s – 49.5s` | 纯矢量全息双选：「留在这里」四连拒绝碎裂 | `m5_reject_01..03` + `m5_shatter` (`40.70s–42.95s`) |
| **M6** | `49.5s – 57.5s` | 2.35:1 宽银幕电影黑边 · 逆光最后触碰 | `voice_05` (`51.00s`) |
| **M7** | `57.5s – 63.0s` | 纯白归零与纸片飘散 | `voice_06` (`58.80s`) |
| **M8** | `63.0s – 68.0s` | 暗蓝余韵片尾落版（`SAVE_04 · COMPLETED`） | 琴弦余韵淡出 |

## 快速开始

### 环境要求

- **Go 1.27+**（默认启用 `github.com/egoist/mygo` Metal GPU 加速，亦支持 `--renderer cpu`）
- **Python 3 + Pillow**（可选，用于运行资产规格与非静音门禁校验）
- **ffmpeg**（可选，使用 `--ffmpeg` 管道编码或压制分享版时需要）

### 1. 校验视觉与音频资产

```bash
python3 scripts/check_assets.py
```

### 2. 打开桌面实时预览窗口（支持拖拽时间轴）

```bash
go run ./cmd/render --preview
```

### 3. 渲染完整 1080p60 成片

```bash
go run ./cmd/render -o output/last_layer_of_color_1080p60.mp4
```

如需压制适合网页分享的 H.264 轻量版：

```bash
ffmpeg -y -i output/last_layer_of_color_1080p60.mp4 \
  -c:v libx264 -crf 19 -pix_fmt yuv420p -movflags +faststart \
  -c:a copy output/last_layer_of_color_web.mp4
```

### 4. 单帧抽检（快速验收任意秒构图与 UI）

```bash
go run ./cmd/render --still 41.62 -o output/still_m5.png
```

### CLI 参数说明

| 参数 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `-o` | `output/last_layer_of_color.mp4` | 输出视频路径（`.mp4`/`.mov`）、图片序列模板（含 `%`）或单帧 PNG 路径 |
| `-root` | `.` | 包含 `assets/` 与 `audio/` 的工作区根目录 |
| `-fps` | `60` | 渲染帧率 |
| `-renderer` | `auto` | 渲染后端：`auto`、`gpu` 或 `cpu` |
| `-ffmpeg` | `false` | 启用 ffmpeg 管道编码输出 |
| `-preview` | `false` | 启动 MyGo 桌面实时预览播放器 |
| `-still` | `-1` | 设为 `>= 0` 时仅导出该秒数对应的单帧 PNG |
| `-voice-only` | `false` | 仅加载 6 轨 Rin 干声（用于生成配乐参考视频） |

## 项目结构

```text
last-layer-of-color/
├── assets/             # 30 张经规格清洗的 PNG 视觉资产（backgrounds / characters / keyframes / props）
├── audio/              # 11 轨 48kHz WAV（voice 6 轨 / bgm 1 轨 / sfx 4 轨）
├── cmd/render/         # 命令行渲染与桌面预览入口
├── internal/
│   ├── timeline/       # 68s 时间轴常量、M0-M8 节拍与 6 句双语台词节点
│   ├── media/          # 并发安全只读 Bitmap 与多轨 Sound 预加载
│   ├── fx/             # 2.5D KenBurns 运镜、光尘/纸片粒子、白闪与 2.35:1 电影黑边
│   ├── ui/             # 原生矢量对话框、黑板终端、M5 全息双选碎裂与片尾落版
│   └── scenes/         # M0-M8 九幕合成编排与多轨音频包络混音
├── scripts/            # 资产分辨率、RGB 通道与非静音 WAV 自动化门禁
└── output/             # 成片输出目录（仓库保留 web 预览版，1080p60 母带由 .gitignore 忽略）
```
