project: last-layer-of-color - 68s 拟 Galgame 概念短片渲染工程与资产仓库
stack: Go 1.27.3 + github.com/egoist/mygo v1.0.0-beta.2 (plugins/render Metal GPU) + ffmpeg + Doubao-Seed-Audio-1.5
directory:
  assets/: 经解剖与规格清洗的 30 张 PNG 视觉资产（4 个子目录：backgrounds/、characters/、keyframes/、props/）
  audio/: Doubao-Seed-Audio-1.5 生成的干声配音、视频参考配乐与音效分轨（4 个子目录：raw/、voice/、bgm/、sfx/）
  cmd/render/: 可执行渲染命令行入口，支持 1080p60 导出、单帧抽检与桌面实时预览
  internal/timeline/: 68s 全片时间轴常量、M0-M8 节拍与 6 句实测日语语音时间戳
  internal/media/: 只读图像 Bitmap 与多轨音频 Sound 预加载层
  internal/fx/: 2.5D KenBurns 运镜、光尘/纸片粒子、转场白闪与 2.35:1 电影黑边
  internal/ui/: 原生矢量拟 Galgame 对话框、黑板终端、M5 全息双选碎裂与片尾落版
  internal/scenes/: M0-M8 九幕合成编排与多轨音频动态包络混音
  scripts/: 资产分辨率、色彩通道与槽位唯一性自动化校验脚本
  output/: MyGo Render 导出的参考视频与最终 1080p60 母带视频
config:
  go.mod: Go 模块定义与 mygo v1.0.0-beta.2 依赖声明
  .gitignore: 忽略编译产物、原始音频元数据文件与超限母带视频
  README.md: 项目简介、九幕时间表与一键渲染/预览指南
