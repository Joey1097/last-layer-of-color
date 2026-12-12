// [INPUT]: 依赖 github.com/egoist/mygo、plugins/render、ui、style 与 internal/media、scenes、timeline
// [OUTPUT]: 提供概念短片命令行渲染器（支持 MP4 导出、单秒静帧抽检、桌面实时预览与仅人声参考视频模式）
// [POS]: cmd/render 的唯一可执行入口，驱动整部短片从 Go 场景编译为 1080p60 视频
// [PROTOCOL]: 变更时更新此头部，然后检查 AGENTS.md
package main

import (
	"context"
	"flag"
	"fmt"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"last-layer-of-color/internal/media"
	"last-layer-of-color/internal/scenes"
	"last-layer-of-color/internal/timeline"
)

func main() {
	out := flag.String("o", "output/last_layer_of_color.mp4", "output video path (.mp4/.mov) or still PNG path")
	root := flag.String("root", ".", "workspace root containing assets/ and audio/")
	fps := flag.Int("fps", timeline.FPS, "frames per second (default 60)")
	voiceOnly := flag.Bool("voice-only", false, "only load Rin voice tracks (for Stage B reference MP4)")
	renderer := flag.String("renderer", "auto", "auto, gpu or cpu")
	useFFmpeg := flag.Bool("ffmpeg", false, "encode via ffmpeg pipe")
	preview := flag.Bool("preview", false, "open live desktop preview window")
	stillSec := flag.Float64("still", -1, "if >= 0, render a single PNG frame at this timestamp (seconds)")
	flag.Parse()

	pack, err := media.Load(*root, *voiceOnly)
	if err != nil {
		log.Fatalf("load media: %v", err)
	}
	comp := scenes.Build(pack, *fps)

	if *preview {
		openPreview(comp, *fps)
		return
	}

	opts := render.Options{
		Renderer: map[string]render.Renderer{
			"auto": render.Auto,
			"gpu":  render.GPU,
			"cpu":  render.CPU,
		}[*renderer],
		Codec: render.H264,
		Progress: func(p render.Progress) {
			if p.Done%(*fps*2) == 0 || p.Done == p.Frames {
				fmt.Printf("\r%s: %d/%d frames (%.1f fps)", p.Renderer, p.Done, p.Frames, float64(p.Done)/max(p.Elapsed.Seconds(), 0.001))
			}
		},
	}
	if *useFFmpeg {
		opts.Encoder = render.FFmpeg
	}

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatalf("mkdir output dir: %v", err)
	}

	// 单帧抽检模式（用于快速视觉验证构图、字幕与对齐精度）
	if *stillSec >= 0 {
		frameIdx := int(math.Round(*stillSec * float64(*fps)))
		frameIdx = max(0, min(frameIdx, comp.Frames-1))
		img, err := render.Still(comp, frameIdx, opts)
		if err != nil {
			log.Fatalf("render still at %.2fs: %v", *stillSec, err)
		}
		f, err := os.Create(*out)
		if err != nil {
			log.Fatalf("create still file: %v", err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			log.Fatalf("encode still png: %v", err)
		}
		abs, _ := filepath.Abs(*out)
		fmt.Printf("Still frame %d (%.2fs) -> %s\n", frameIdx, *stillSec, abs)
		return
	}

	start := time.Now()
	if strings.Contains(*out, "%") {
		err = render.Images(context.Background(), comp, *out, opts)
	} else {
		err = render.Video(context.Background(), comp, *out, opts)
	}
	fmt.Println()
	if err != nil {
		log.Fatalf("render failed: %v", err)
	}
	abs, _ := filepath.Abs(*out)
	fmt.Printf("Rendered %s in %v (BGM=%v, SFX=%v)\n", abs, time.Since(start).Round(time.Millisecond), pack.BGM != nil, pack.SFX != nil)
}

func openPreview(comp render.Composition, fps int) {
	player, err := render.NewPlayer(comp)
	if err != nil {
		log.Fatal(err)
	}
	player.SetLoop(true)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Last Layer of Color · MyGo Preview", Width: 1120, Height: 680,
			Content: ui.View(func() {
				seek := ui.NewSignal(0.0)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(10)).Children(func() {
					ui.Video(player).Style(s.Grow(1), s.Width(s.Fill))
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.Button(func() string {
							if player.IsPlaying() {
								return "Pause"
							}
							return "Play"
						}).Style(s.Width(72)).OnClick(func() {
							if player.Playing() {
								player.Pause()
							} else {
								player.Play()
							}
						})
						ui.Watch(func() float64 { return player.Position().Seconds() }, func(v, _ float64) { seek.Set(v) })
						ui.Watch(seek.Get, func(v, _ float64) {
							if math.Abs(v-player.Position().Seconds()) > 0.3 {
								player.Seek(time.Duration(v * float64(time.Second)))
							}
						})
						ui.Slider(seek, 0, ui.Untrack(func() float64 { return player.Duration().Seconds() })).Label("Timeline").Style(s.Grow(1))
						ui.Text(func() string { return fmt.Sprintf("%.2fs / f%d", player.Position().Seconds(), int(player.Position().Seconds()*float64(fps))) }).Style(s.Width(110))
					})
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	os.Exit(0)
}
