// [INPUT]: 依赖 github.com/egoist/mygo/plugins/render、style、ui 与 internal/timeline
// [OUTPUT]: 提供 2.5D KenBurns 运镜图层、漂浮光尘/水彩碎屑粒子画布、纯白转场、暗角与 2.35:1 宽银幕黑边
// [POS]: internal/fx 的视觉特效库，被 internal/scenes 在各幕组合调用
// [PROTOCOL]: 变更时更新此头部，然后检查 AGENTS.md
package fx

import (
	"math"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"last-layer-of-color/internal/timeline"
)

// ==============================================================================
// 2.5D 电影运镜图像层
// ==============================================================================

// Motion 定义单个镜头的 2.5D 缩放与平移轨迹（单位：DIP）。
type Motion struct {
	ScaleFrom float64
	ScaleTo   float64
	XFrom     float64
	XTo       float64
	YFrom     float64
	YTo       float64
	FadeInS   float64
	FadeOutS  float64
}

// KenBurns 绘制全屏铺满、平滑 2.5D 运镜的图像层。
func KenBurns(f render.Frame, bm *ui.Bitmap, m Motion) {
	if bm == nil {
		return
	}
	dur := float64(f.Count) / f.FPS
	ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
		s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			t := f.Seconds()
			p := timeline.EaseInOutCubic(t / max(dur, 0.001))
			sc := m.ScaleFrom + (m.ScaleTo-m.ScaleFrom)*p
			tx := m.XFrom + (m.XTo-m.XFrom)*p
			ty := m.YFrom + (m.YTo-m.YFrom)*p

			op := 1.0
			if m.FadeInS > 0 && t < m.FadeInS {
				op *= timeline.Smoothstep(0, m.FadeInS, t)
			}
			if m.FadeOutS > 0 && t > dur-m.FadeOutS {
				op *= 1 - timeline.Smoothstep(dur-m.FadeOutS, dur, t)
			}
			return s.Of(
				s.Scale(float32(sc)),
				s.X(float32(tx)),
				s.Y(float32(ty)),
				s.Opacity(float32(timeline.Clamp01(op))),
			)
		}),
	).Children(func() {
		ui.Image(bm).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

// ==============================================================================
// 粒子与氛围叠加画布
// ==============================================================================

// DustConfig 控制漂浮微尘或水彩白蚀粒子的运动参数。
type DustConfig struct {
	Count     int
	Seed      uint32
	Color     [3]uint8
	BaseAlpha float64
	DriftX    float64 // DIP / sec
	DriftY    float64 // DIP / sec
	MinSize   float64
	MaxSize   float64
	Diamond   bool // true 时绘制棱形/纸片碎片，false 时绘制柔和圆点
	AlphaFn   func(t float64) float64
}

// DustParticles 使用 GPU Path 绘制确定性伪随机漂浮光尘或白蚀纸片。
func DustParticles(f render.Frame, cfg DustConfig) {
	box := ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
	)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := f.Seconds()
		globalA := 1.0
		if cfg.AlphaFn != nil {
			globalA = timeline.Clamp01(cfg.AlphaFn(t))
		}
		if globalA <= 0.005 {
			return
		}
		w, h := float64(r.W), float64(r.H)
		for i := 0; i < cfg.Count; i++ {
			h1 := hash01(cfg.Seed + uint32(i)*7919 + 1)
			h2 := hash01(cfg.Seed + uint32(i)*104729 + 3)
			h3 := hash01(cfg.Seed + uint32(i)*15485863 + 7)
			h4 := hash01(cfg.Seed + uint32(i)*32452843 + 11)

			speed := 0.55 + 0.9*h3
			x := math.Mod(h1*w+cfg.DriftX*speed*t+math.Sin(t*0.9+h4*6.28)*14, w+80)
			if x < -40 {
				x += w + 80
			}
			y := math.Mod(h2*h+cfg.DriftY*speed*t+math.Cos(t*0.7+h1*6.28)*10, h+80)
			if y < -40 {
				y += h + 80
			}
			sz := cfg.MinSize + (cfg.MaxSize-cfg.MinSize)*h4
			pulse := 0.45 + 0.55*math.Sin(t*(1.4+h3*1.8)+h2*6.28)
			alpha := cfg.BaseAlpha * pulse * globalA
			if alpha <= 0.01 {
				continue
			}
			col := s.RGBA(cfg.Color[0], cfg.Color[1], cfg.Color[2], float32(alpha))
			if cfg.Diamond {
				ang := t*(0.6+h3) + h1*6.28
				drawShard(p, float32(x), float32(y), float32(sz), float32(ang), col)
			} else {
				p.Fill(ui.Rect{
					X: float32(x - sz/2),
					Y: float32(y - sz/2),
					W: float32(sz),
					H: float32(sz),
				}, col, float32(sz/2))
			}
		}
	})
	ui.Effect(func() {
		f.Exact()
		box.Repaint()
	})
}

func drawShard(p *ui.Painter, cx, cy, sz, ang float32, col s.Color) {
	ca, sa := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
	pts := [4][2]float32{
		{0, -sz},
		{sz * 0.55, 0},
		{0, sz * 0.85},
		{-sz * 0.45, sz * 0.1},
	}
	var path ui.Path
	for i, pt := range pts {
		rx := cx + pt[0]*ca - pt[1]*sa
		ry := cy + pt[0]*sa + pt[1]*ca
		if i == 0 {
			path.MoveTo(rx, ry)
		} else {
			path.LineTo(rx, ry)
		}
	}
	path.Close()
	p.FillPath(&path, col)
}

// ==============================================================================
// 纯白闪光、扫描线微颤与电影 2.35:1 宽银幕黑边
// ==============================================================================

// FlashOverlay 绘制受动态透明度控制的全屏纯色遮罩（用于白闪或淡黑转场）。
func FlashOverlay(f render.Frame, r, g, b uint8, alphaFn func(t float64) float64) {
	ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
		s.Dynamic(func() s.Attr {
			a := timeline.Clamp01(alphaFn(f.Seconds()))
			if a <= 0.001 {
				return s.Opacity(0)
			}
			return s.Of(s.Background(s.RGBA(r, g, b, float32(a))), s.Opacity(1))
		}),
	)
}

// Vignette 绘制极克制的电影感暗角，聚拢视觉中心。
func Vignette(alpha float32) {
	box := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillGradient(ui.Rect{X: 0, Y: 0, W: r.W, H: r.H * 0.24}, ui.LinearGradient{
			From: s.RGBA(6, 10, 22, alpha), To: s.RGBA(6, 10, 22, 0), Angle: 180,
		}, 0)
		p.FillGradient(ui.Rect{X: 0, Y: r.H * 0.72, W: r.W, H: r.H * 0.28}, ui.LinearGradient{
			From: s.RGBA(6, 10, 22, 0), To: s.RGBA(6, 10, 22, alpha*1.25), Angle: 180,
		}, 0)
	})
}

// Letterbox 绘制优雅推入的 2.35:1 电影宽银幕上下黑边（单边最大高度 64 DIP）。
func Letterbox(f render.Frame, progressFn func(t float64) float64) {
	box := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		prog := timeline.Clamp01(progressFn(f.Seconds()))
		if prog <= 0.001 {
			return
		}
		barH := float32(64.0 * prog)
		ink := s.RGBA(5, 7, 13, 0.98)
		p.Fill(ui.Rect{X: 0, Y: 0, W: r.W, H: barH}, ink, 0)
		p.Fill(ui.Rect{X: 0, Y: r.H - barH, W: r.W, H: barH}, ink, 0)
	})
	ui.Effect(func() {
		f.Exact()
		box.Repaint()
	})
}

// ScanlineGlitch 在局部时刻绘制极细腻的旧存档水平扫描线与微弱数据裂隙。
func ScanlineGlitch(f render.Frame, intensityFn func(t float64) float64) {
	box := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := f.Seconds()
		inten := timeline.Clamp01(intensityFn(t))
		if inten <= 0.01 {
			return
		}
		frame := uint32(f.Index())
		for i := 0; i < 6; i++ {
			seed := frame*37 + uint32(i)*193
			if hash01(seed) > inten*0.75 {
				continue
			}
			y := float32(hash01(seed+1)) * r.H
			h := float32(1.0 + hash01(seed+2)*3.5)
			a := float32((0.08 + hash01(seed+3)*0.22) * inten)
			p.Fill(ui.Rect{X: 0, Y: y, W: r.W, H: h}, s.RGBA(225, 238, 255, a), 0)
		}
	})
	ui.Effect(func() {
		f.Exact()
		box.Repaint()
	})
}

func hash01(n uint32) float64 {
	n = (n ^ 61) ^ (n >> 16)
	n += n << 3
	n ^= n >> 4
	n *= 0x27d4eb2d
	n ^= n >> 15
	return float64(n&0x00ffffff) / float64(0x01000000)
}
