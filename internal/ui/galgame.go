// [INPUT]: 依赖 github.com/egoist/mygo/plugins/render、style、ui 与 internal/timeline
// [OUTPUT]: 提供拟 Galgame 矢量对话框、黑板读档终端、M5 纯矢量全息双选与左框碎裂演出、宽银幕字幕与片尾落版组件
// [POS]: internal/ui 的唯一视觉界面层，负责全片从「实机 Galgame -> UI 剥落 -> 纯电影」的视觉演进
// [PROTOCOL]: 变更时更新此头部，然后检查 AGENTS.md
package galui

import (
	"math"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"last-layer-of-color/internal/timeline"
)

// ==============================================================================
// Design Tokens（严格锚定 rin_master_v01 五色板与 ui_base_v01 / shot06 切角菱形语言）
// ==============================================================================

const (
	fontSans  = "PingFang SC"
	fontSerif = "Songti SC"
	fontMono  = "Menlo"
)

// drawCentered 使用 Layout.Width 实现像素级绝对居中文本绘制。
func drawCentered(p *ui.Painter, txt string, st s.Attr, cx, y, maxW float32, c s.Color) {
	if txt == "" {
		return
	}
	l := p.ShapeText(txt, st, maxW)
	p.Text(l, cx-l.Width/2, y, c)
}

// ==============================================================================
// M0：黑板中央系统读档终端
// ==============================================================================

// BlackboardBootOverlay 在 M0 黑板留白处打出尘封存档冷启动日志。
func BlackboardBootOverlay(f render.Frame) {
	box := ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
	)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := f.Seconds()
		fadeOut := 1.0 - timeline.Smoothstep(3.85, 4.45, t)
		if fadeOut <= 0.005 {
			return
		}

		panelX := float32(276)
		panelY := float32(162)
		panelW := float32(430)

		line1 := timeline.Typewriter("> LOADING  SAVE_04.DAT ...", timeline.Smoothstep(0.25, 1.35, t))
		line2 := timeline.Typewriter("> 上次读取时间 :  2,190 天前", timeline.Smoothstep(1.30, 2.35, t))
		line3Prefix := timeline.Typewriter("> 色彩渲染层残余 :  ", timeline.Smoothstep(2.25, 3.05, t))
		showRedNum := t >= 3.05

		monoStyle := s.Of(s.Font(fontMono), s.FontSize(14), s.LetterSpacing(0.8))

		// 顶部细线与朱红小菱形
		lineAlpha := float32(0.45 * fadeOut * timeline.Smoothstep(0.1, 0.6, t))
		p.Line(panelX, panelY-16, panelX+panelW*float32(timeline.Smoothstep(0.1, 0.9, t)), panelY-16, 1, s.RGBA(186, 214, 245, lineAlpha))
		drawDiamond(p, panelX, panelY-16, 3.8, s.RGBA(232, 76, 43, float32(0.95*fadeOut)))

		var curX, curY float32
		if line1 != "" {
			l := p.ShapeText(line1, monoStyle, panelW)
			p.Text(l, panelX+8, panelY, s.RGBA(228, 238, 250, float32(0.94*fadeOut)))
			curX, curY = panelX+12+l.Width, panelY
		}
		if line2 != "" {
			l := p.ShapeText(line2, monoStyle, panelW)
			p.Text(l, panelX+8, panelY+34, s.RGBA(194, 210, 230, float32(0.88*fadeOut)))
			curX, curY = panelX+12+l.Width, panelY+34
		}
		if line3Prefix != "" {
			l := p.ShapeText(line3Prefix, monoStyle, panelW)
			p.Text(l, panelX+8, panelY+68, s.RGBA(194, 210, 230, float32(0.88*fadeOut)))
			curX, curY = panelX+10+l.Width, panelY+68
		}

		if showRedNum {
			pulse := 0.72 + 0.28*math.Sin((t-3.05)*10.0)
			l01 := p.ShapeText("01", s.Of(s.Font(fontMono), s.FontSize(15.5), s.FontWeight(s.Bold)), 40)
			p.Text(l01, curX+2, panelY+66.5, s.RGBA(238, 82, 48, float32(pulse*fadeOut)))
			lRest := p.ShapeText(" / 256  [CRITICAL]", s.Of(s.Font(fontMono), s.FontSize(13)), 220)
			p.Text(lRest, curX+4+l01.Width, panelY+69, s.RGBA(178, 196, 218, float32(0.80*fadeOut)))
			curX = curX + 10 + l01.Width + lRest.Width
			curY = panelY + 68
		}

		// 紧随行尾闪烁的朱红方块光标
		if int(t*3.2)%2 == 0 && t > 0.25 && t < 4.1 {
			p.Fill(ui.Rect{X: curX, Y: curY + 2, W: 7, H: 14}, s.RGBA(232, 76, 43, float32(0.82*fadeOut)), 1)
		}
	})
	ui.Effect(func() {
		f.Exact()
		box.Repaint()
	})
}

// ==============================================================================
// M2：CG 图鉴档案微标（单行完整无折行）
// ==============================================================================

// ArchiveBadge 在左上角绘制克制的破损 CG 图鉴角标。
func ArchiveBadge(f render.Frame, text string) {
	box := ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
	)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := f.Seconds()
		dur := float64(f.Count) / f.FPS
		a := timeline.Smoothstep(0.3, 0.9, t) * (1 - timeline.Smoothstep(dur-0.8, dur, t))
		if a <= 0.01 {
			return
		}
		x, y := float32(34), float32(26)
		l := p.ShapeText(text, s.Of(s.Font(fontMono), s.FontSize(10.5), s.LetterSpacing(0.8)), 340)
		bw := l.Width + 36
		p.Fill(ui.Rect{X: x, Y: y, W: bw, H: 26}, s.RGBA(10, 16, 30, float32(0.62*a)), 3)
		p.Border(ui.Rect{X: x, Y: y, W: bw, H: 26}, s.RGBA(168, 206, 255, float32(0.38*a)), 1, 3)
		drawDiamond(p, x+13, y+13, 3.2, s.RGBA(232, 76, 43, float32((0.6+0.4*math.Sin(t*5))*a)))
		p.Text(l, x+24, y+6.5, s.RGBA(220, 232, 248, float32(0.90*a)))
	})
	ui.Effect(func() {
		f.Exact()
		box.Repaint()
	})
}

// ==============================================================================
// M1-M4：原生矢量拟 Galgame 底部对话框（支持渐进腐坏与剥落解体）
// ==============================================================================

// DialogueOpts 配置单段 Galgame 对话框演出。
type DialogueOpts struct {
	SpeakerZH string
	SpeakerEN string
	TextZH    string
	TextJP    string
	TypeStart float64
	TypeDur   float64
	FadeIn    float64
	FadeOut   float64
	DecayFn   func(t float64) float64
}

// DialogueBox 绘制高精度的矢量切角 Galgame 对话框。
func DialogueBox(f render.Frame, opts DialogueOpts) {
	box := ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
	)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := f.Seconds()
		dur := float64(f.Count) / f.FPS

		op := 1.0
		if opts.FadeIn > 0 && t < opts.FadeIn {
			op *= timeline.Smoothstep(0, opts.FadeIn, t)
		}
		if opts.FadeOut > 0 && t > dur-opts.FadeOut {
			op *= 1 - timeline.Smoothstep(dur-opts.FadeOut, dur, t)
		}
		if op <= 0.005 {
			return
		}

		decay := 0.0
		if opts.DecayFn != nil {
			decay = timeline.Clamp01(opts.DecayFn(t))
		}

		bx := float32(72)
		by := float32(394)
		bw := float32(816)
		bh := float32(114)
		chamfer := float32(14)

		frameOp := op * (1.0 - timeline.Smoothstep(0.55, 0.95, decay))

		if frameOp > 0.01 {
			bgPath := chamferRect(bx, by, bw, bh, chamfer)
			p.FillPathGradient(bgPath, ui.LinearGradient{
				From:  s.RGBA(11, 18, 34, float32(0.82*frameOp)),
				To:    s.RGBA(17, 27, 48, float32(0.70*frameOp)),
				Angle: 180,
			})
			p.FillGradient(ui.Rect{X: bx + chamfer, Y: by, W: bw - 2*chamfer, H: 18}, ui.LinearGradient{
				From:  s.RGBA(186, 218, 255, float32(0.11*frameOp)),
				To:    s.RGBA(186, 218, 255, 0),
				Angle: 180,
			}, 0)

			if decay < 0.15 {
				p.StrokePath(bgPath, 1.2, s.RGBA(168, 210, 255, float32(0.68*frameOp)))
			} else {
				cut := bw * float32(1.0-0.42*decay)
				var broken ui.Path
				broken.MoveTo(bx+cut, by)
				broken.LineTo(bx+chamfer, by)
				broken.LineTo(bx, by+chamfer)
				broken.LineTo(bx, by+bh-chamfer)
				broken.LineTo(bx+chamfer, by+bh)
				broken.LineTo(bx+cut*0.86, by+bh)
				p.StrokePath(&broken, 1.2, s.RGBA(198, 224, 255, float32(0.62*frameOp)))
			}

			p.Line(bx-8, by+18, bx-8, by+bh-18, 1.0, s.RGBA(168, 210, 255, float32(0.38*frameOp)))
			drawDiamond(p, bx-8, by+12, 3.0, s.RGBA(232, 76, 43, float32(0.85*frameOp)))
			drawDiamond(p, bx+bw-chamfer-4, by+bh, 3.2, s.RGBA(168, 210, 255, float32(0.75*frameOp*(1-decay))))

			if opts.SpeakerZH != "" {
				nx, ny, nw, nh := bx+16, by-28, float32(138), float32(28)
				namePath := tagPath(nx, ny, nw, nh, 12)
				p.FillPath(namePath, s.RGBA(16, 25, 45, float32(0.90*frameOp)))
				p.StrokePath(namePath, 1.1, s.RGBA(168, 210, 255, float32(0.65*frameOp)))
				p.Fill(ui.Rect{X: nx + 10, Y: ny + 6, W: 3, H: 16}, s.RGBA(232, 76, 43, float32(0.95*frameOp)), 1)
				lName := p.ShapeText(opts.SpeakerZH, s.Of(s.Font(fontSans), s.FontSize(14), s.FontWeight(s.Semibold), s.LetterSpacing(2)), 60)
				p.Text(lName, nx+21, ny+5, s.RGBA(244, 248, 255, float32(0.96*frameOp)))
				if opts.SpeakerEN != "" {
					lEn := p.ShapeText(opts.SpeakerEN, s.Of(s.Font(fontMono), s.FontSize(10), s.LetterSpacing(1.5)), 60)
					p.Text(lEn, nx+62, ny+8.5, s.RGBA(168, 194, 224, float32(0.72*frameOp)))
				}
			}

			drawHUDChip := func(label string, cx float32, dim float64) {
				if dim <= 0.02 {
					return
				}
				lc := p.ShapeText(label, s.Of(s.Font(fontMono), s.FontSize(9.5), s.LetterSpacing(1.0)), 44)
				p.Text(lc, cx, by+11, s.RGBA(175, 200, 232, float32(0.58*frameOp*dim)))
			}
			drawHUDChip("AUTO", bx+bw-154, 1.0-decay*0.3)
			drawHUDChip("LOG", bx+bw-106, 1.0-decay*0.5)
			saveDim := 1.0
			if decay > 0.2 {
				if decay > 0.45 {
					saveDim = 0
				} else if int(t*14)%2 == 0 {
					saveDim = 0.2
				}
			}
			drawHUDChip("SAVE", bx+bw-66, saveDim)

			if decay > 0.25 {
				shatter := timeline.Clamp01((decay - 0.25) / 0.75)
				for i := 0; i < 26; i++ {
					h1 := uiHash(uint32(i)*977 + 13)
					h2 := uiHash(uint32(i)*1999 + 29)
					h3 := uiHash(uint32(i)*3571 + 47)
					sx := bx + bw*(0.62+0.38*float32(h1)) + float32(shatter*(35+95*h2))
					sy := by + bh*float32(h2) - float32(shatter*(12+28*h3))
					sz := float32(2.5 + 5.5*h3)
					sa := float32(op * (1 - shatter*0.6) * (0.35 + 0.45*h1))
					if sa > 0.01 {
						drawDiamond(p, sx, sy, sz, s.RGBA(240, 246, 255, sa))
					}
				}
			}
		}

		typeProg := timeline.Clamp01((t - opts.TypeStart) / max(opts.TypeDur, 0.01))
		shownZH := timeline.Typewriter(opts.TextZH, typeProg)
		shownJP := timeline.Typewriter(opts.TextJP, timeline.Clamp01((t-opts.TypeStart)/max(opts.TypeDur*0.95, 0.01)))

		isFloating := decay >= 0.85
		if isFloating {
			// M4 框体解体后：底部柔和渐变暗衬 + 绝对居中悬浮台词
			p.FillGradient(ui.Rect{X: 0, Y: by - 12, W: r.W, H: 158}, ui.LinearGradient{
				From: s.RGBA(14, 24, 46, 0), To: s.RGBA(14, 24, 46, float32(0.58*op)), Angle: 180,
			}, 0)
			drawCentered(p, shownZH, s.Of(s.Font(fontSans), s.FontSize(20), s.FontWeight(s.Medium), s.LetterSpacing(1.5)), 480, by+34, 800, s.RGBA(252, 254, 255, float32(0.98*op)))
			drawCentered(p, shownJP, s.Of(s.Font(fontSans), s.FontSize(12), s.LetterSpacing(0.8)), 480, by+68, 800, s.RGBA(218, 232, 248, float32(0.82*op)))
			return
		}

		tx := bx + 34
		tw := bw - 68
		textColor := s.RGBA(242, 246, 252, float32(0.96*op))
		if opts.SpeakerZH == "" {
			textColor = s.RGBA(205, 218, 236, float32(0.90*op))
		}
		if shownZH != "" {
			lzh := p.ShapeText(shownZH, s.Of(s.Font(fontSans), s.FontSize(18.5), s.FontWeight(s.Medium), s.LineHeight(1.55), s.LetterSpacing(0.8)), tw)
			p.Text(lzh, tx, by+28, textColor)
		}
		if shownJP != "" {
			ljp := p.ShapeText(shownJP, s.Of(s.Font(fontSans), s.FontSize(11.5), s.LetterSpacing(0.6)), tw)
			p.Text(ljp, tx+4, by+74, s.RGBA(168, 188, 216, float32(0.70*op)))
		}

		if typeProg >= 0.99 && frameOp > 0.1 {
			bob := float32(math.Sin(t*5.0) * 2.2)
			triX, triY := bx+bw-28, by+bh-20+bob
			var tri ui.Path
			tri.MoveTo(triX-5, triY-3)
			tri.LineTo(triX+5, triY-3)
			tri.LineTo(triX, triY+4)
			tri.Close()
			p.FillPath(&tri, s.RGBA(232, 76, 43, float32(0.90*frameOp)))
		}
	})
	ui.Effect(func() {
		f.Exact()
		box.Repaint()
	})
}

// ==============================================================================
// M5：纯矢量全息双选框 + 左框褪白碎裂 + 右框朱红微光 Meta 高潮
// ==============================================================================

// ChoiceMetaOverlay 在纯净黄昏教室上以原生矢量绘制三枚全息切角框、四击递进挣扎、裂纹、01/256 拒签呼应与左框崩解。
func ChoiceMetaOverlay(f render.Frame) {
	box := ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
	)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := f.Seconds() // M5 相对秒 [0 .. 10.7s]，对应全局 38.8s .. 49.5s

		topRect := ui.Rect{X: 144, Y: 52, W: 672, H: 96}
		leftRect := ui.Rect{X: 94, Y: 304, W: 344, H: 46}
		rightRect := ui.Rect{X: 522, Y: 304, W: 344, H: 46}

		// 四击递进挣扎精确时间节点（对应全局 40.70s / 41.55s / 42.15s / 42.95s / 48.10s）
		const (
			hit1T       = 1.90 // 第 1 击：初点弹回 + 裂纹 + RENDER_LAYER_INSUFFICIENT
			hit2T       = 2.75 // 第 2 击：不甘再点 + 裂纹扩展 + 掉字 + CANNOT_KEEP // 01/256
			hit3T       = 3.35 // 第 3 击：急促连点 + 满框裂纹 + 朱红警示脉冲 + 边缘碎屑
			hit4T       = 4.15 // 第 4 击：最后重击 -> 轰然崩解为 96 片漫天碎纸
			shatterEndT = 6.55 // 碎纸彻底消散，光标僵住后准备离去
			rightHoverT = 8.15 // 光标沉重滑抵【好好道别】
			rightClickT = 9.30 // 点击【好好道别】-> 纯白强光
		)

		sceneOut := 1.0 - timeline.Smoothstep(9.5, 10.35, t)

		// 1. 顶框全息询问
		topA := timeline.Smoothstep(0.15, 0.75, t) * sceneOut
		if topA > 0.01 {
			drawHoloFrame(p, topRect, 14, s.RGBA(14, 24, 46, float32(0.62*topA)), [3]uint8{168, 212, 255}, float32(topA), true)
			qZH := timeline.Typewriter("最后一层色彩即将消散。是否关闭此存档？", timeline.Smoothstep(0.20, 1.55, t))
			qJP := timeline.Typewriter("最後の色彩層が消失します。セーブデータを閉じますか？", timeline.Smoothstep(0.45, 1.70, t))
			drawCentered(p, qZH, s.Of(s.Font(fontSans), s.FontSize(18.5), s.FontWeight(s.Medium), s.LetterSpacing(1.8)), 480, topRect.Y+22, topRect.W-40, s.RGBA(242, 248, 255, float32(0.96*topA)))
			drawCentered(p, qJP, s.Of(s.Font(fontSans), s.FontSize(11.5), s.LetterSpacing(0.8)), 480, topRect.Y+56, topRect.W-40, s.RGBA(178, 208, 242, float32(0.76*topA)))
		}

		optA := timeline.Smoothstep(0.60, 1.20, t) * sceneOut
		shatterP := timeline.Clamp01((t - hit4T) / (shatterEndT - hit4T))

		// 计算四次点击带来的受阻抖动、压陷与损坏等级
		shakeX := float32(0)
		pressInset := float32(0)
		damageStage := 0
		if t >= hit1T {
			damageStage = 1
			shakeX += dampedShake(t-hit1T, 0.36, 7.5, 58)
			pressInset += clickBump(t-hit1T, 0.20, 2.2)
		}
		if t >= hit2T {
			damageStage = 2
			shakeX += dampedShake(t-hit2T, 0.40, 10.5, 68)
			pressInset += clickBump(t-hit2T, 0.20, 2.8)
		}
		if t >= hit3T {
			damageStage = 3
			shakeX += dampedShake(t-hit3T, 0.46, 13.5, 82)
			pressInset += clickBump(t-hit3T, 0.22, 3.2)
		}
		if t >= hit4T {
			damageStage = 4
			shakeX += dampedShake(t-hit4T, 0.30, 8.0, 95)
		}

		// 2. 左选项【留在这里】：四击递进挣扎 -> 裂纹蔓延 -> 01/256 拒签呼应 -> 彻底崩解
		if optA > 0.01 {
			leftExist := 1.0 - timeline.Smoothstep(0.05, 0.48, shatterP)
			jr := ui.Rect{
				X: leftRect.X + shakeX + pressInset,
				Y: leftRect.Y + pressInset*0.45,
				W: leftRect.W - pressInset*2,
				H: leftRect.H - pressInset*0.9,
			}

			if leftExist > 0.01 {
				// 颜色随打击递进褪灰，第 3 击瞬间闪现一抹朱红警示脉冲
				fadeGray := float64(damageStage) * 0.28
				if fadeGray > 0.85 {
					fadeGray = 0.85
				}
				rCol := uint8(168 + (208-168)*fadeGray)
				gCol := uint8(212 + (214-212)*fadeGray)
				bCol := uint8(255 + (222-255)*fadeGray)
				redAlert := 0.0
				if t >= hit2T && t < hit2T+0.28 {
					redAlert = (1 - (t-hit2T)/0.28) * 0.55
				}
				if t >= hit3T && t < hit3T+0.42 {
					redAlert = (1 - (t-hit3T)/0.42) * 0.92
				}
				rCol = uint8(float64(rCol)*(1-redAlert) + 236*redAlert)
				gCol = uint8(float64(gCol)*(1-redAlert) + 86*redAlert)
				bCol = uint8(float64(bCol)*(1-redAlert) + 60*redAlert)

				fillA := (0.58 - 0.08*float64(damageStage)) * optA * leftExist
				if fillA < 0.18*optA*leftExist {
					fillA = 0.18 * optA * leftExist
				}
				drawHoloFrame(p, jr, 10, s.RGBA(14+uint8(32*redAlert), 24, 46-uint8(10*redAlert), float32(fillA)), [3]uint8{rCol, gCol, bCol}, float32(optA*leftExist), false)

				// 裂纹逐击蔓延（1 击 3 条 -> 2 击 7 条 -> 3 击 13 条）
				if damageStage >= 1 {
					drawOptionCracks(p, jr, damageStage, float32(optA*leftExist))
				}

				// 每次点击产生一圈迅速熄灭的灰白“拒按死环”
				for _, ht := range []float64{hit1T, hit2T, hit3T} {
					if t >= ht && t < ht+0.36 {
						rp := (t - ht) / 0.36
						rad := float32(6 + rp*34)
						ra := float32((1 - rp) * 0.72)
						p.Border(ui.Rect{X: 282 - rad, Y: 327 - rad, W: rad * 2, H: rad * 2}, s.RGBA(225, 232, 242, ra), 1.4, rad)
					}
				}

				// 第 4 击瞬间过曝白闪
				if t >= hit4T && t < hit4T+0.28 {
					pulse := 1.0 - (t-hit4T)/0.28
					p.FillPath(chamferRect(jr.X, jr.Y, jr.W, jr.H, 10), s.RGBA(255, 255, 255, float32(0.72*pulse)))
				}

				// 文字随打击逐步褪灰并局部缺损掉字
				label := "留在这里"
				if damageStage == 2 && int(t*24)%3 == 0 {
					label = "留在这□"
				} else if damageStage >= 3 {
					if int(t*20)%2 == 0 {
						label = "留□这□"
					} else {
						label = "留在这□"
					}
				}
				txtAlpha := (0.96 - 0.16*float64(damageStage)) * optA * leftExist
				txtTone := uint8(242 - 28*damageStage)
				drawCentered(p, label, s.Of(s.Font(fontSans), s.FontSize(16.5), s.FontWeight(s.Medium), s.LetterSpacing(3.5)), jr.X+jr.W/2, jr.Y+11.5, jr.W-30, s.RGBA(txtTone, txtTone+2, txtTone+8, float32(txtAlpha)))

				// 第 3 击起，框体边缘提前震落 16 片细碎白屑
				if t >= hit3T && t < hit4T {
					preP := timeline.Clamp01((t - hit3T) / (hit4T - hit3T))
					for i := 0; i < 16; i++ {
						h1 := uiHash(uint32(i)*811 + 3)
						h2 := uiHash(uint32(i)*1607 + 19)
						px := jr.X + float32(h1)*jr.W + float32(preP*(12+30*h2))
						py := jr.Y + float32(h2)*jr.H + float32(preP*(18+24*h1))
						sz := float32(2.2 + 3.2*h1)
						sa := float32((1 - preP) * 0.65)
						if sa > 0.02 {
							drawShardPoly(p, px, py, sz, float32(preP*4+h2*6), s.RGBA(235, 242, 252, sa))
						}
					}
				}
			}

			// 框下极简等宽系统拒签提示（与开篇黑板 01/256 形成伏笔闭环，带极克制暗衬保证亮桌面高可读性）
			if t >= hit1T && leftExist > 0.02 {
				errY := leftRect.Y + leftRect.H + 10
				errA := timeline.Smoothstep(hit1T, hit1T+0.12, t) * leftExist * optA
				errX := leftRect.X + shakeX*0.5
				p.Fill(ui.Rect{X: errX + 26, Y: errY - 3, W: leftRect.W - 52, H: 19}, s.RGBA(10, 16, 30, float32(0.56*errA)), 3)
				if t < hit2T {
					drawCentered(p, "> ERROR: RENDER_LAYER_INSUFFICIENT", s.Of(s.Font(fontMono), s.FontSize(10.5), s.LetterSpacing(0.8)), errX+leftRect.W/2, errY, 360, s.RGBA(218, 230, 246, float32(0.92*errA)))
				} else {
					prefix := "> CANNOT_KEEP // "
					mid := "01"
					suffix := " / 256"
					stMono := s.Of(s.Font(fontMono), s.FontSize(10.5), s.LetterSpacing(0.8))
					stBold := s.Of(s.Font(fontMono), s.FontSize(11.0), s.FontWeight(s.Bold), s.LetterSpacing(0.8))
					lp := p.ShapeText(prefix, stMono, 200)
					lm := p.ShapeText(mid, stBold, 40)
					ls := p.ShapeText(suffix, stMono, 100)
					gap := float32(6)
					totalW := lp.Width + gap + lm.Width + ls.Width
					sx := errX + leftRect.W/2 - totalW/2
					p.Text(lp, sx, errY, s.RGBA(224, 234, 248, float32(0.92*errA)))
					pulse := 0.78 + 0.22*math.Sin(t*18)
					p.Text(lm, sx+lp.Width+gap, errY-0.5, s.RGBA(244, 88, 54, float32(pulse*errA)))
					p.Text(ls, sx+lp.Width+gap+lm.Width, errY, s.RGBA(198, 212, 232, float32(0.86*errA)))
				}
			}

			// 第 4 击后：96 片白色/微蓝碎纸光粒连同拒签行轰然向右飘散消失！
			if shatterP > 0.01 {
				for i := 0; i < 96; i++ {
					h1 := uiHash(uint32(i)*1237 + 5)
					h2 := uiHash(uint32(i)*2689 + 17)
					h3 := uiHash(uint32(i)*4093 + 31)
					h4 := uiHash(uint32(i)*6133 + 53)

					localP := timeline.Clamp01((shatterP - h1*0.18) / 0.82)
					if localP <= 0 || localP >= 1 {
						continue
					}
					ep := timeline.EaseOutCubic(localP)
					px := leftRect.X + float32(h1)*leftRect.W + float32(ep*(68+230*h3))
					py := leftRect.Y + float32(h2)*(leftRect.H+16) - float32(ep*(18+78*h4)) + float32(math.Sin(localP*6+h2*6.28)*10)
					sz := float32((2.8 + 7.8*h4) * (1 - localP*0.42))
					ang := float32(h1*6.28 + localP*(3.2+4.5*h3))
					sa := float32((1 - timeline.Smoothstep(0.48, 1.0, localP)) * (0.58 + 0.38*h2) * sceneOut)
					if sa > 0.01 {
						// 少量碎片带着最后一点极微弱的朱红警示余烬
						if i%17 == 0 && localP < 0.45 {
							drawShardPoly(p, px, py, sz, ang, s.RGBA(240, 128, 102, sa*0.85))
						} else {
							drawShardPoly(p, px, py, sz, ang, s.RGBA(238, 245, 255, sa))
						}
					}
				}
			}

			// 3. 右选项【好好道别】：光标沉重滑近时点亮全片最后一道温暖朱红微光
			rightHover := timeline.Smoothstep(rightHoverT-0.55, rightHoverT, t)
			br := uint8(168 + (238-168)*rightHover)
			bg := uint8(212 + (94-212)*rightHover)
			bb := uint8(255 + (64-255)*rightHover)
			bgFill := s.RGBA(
				uint8(14+38*rightHover),
				uint8(24+6*rightHover),
				uint8(46-12*rightHover),
				float32((0.54+0.18*rightHover)*optA),
			)
			drawHoloFrame(p, rightRect, 10, bgFill, [3]uint8{br, bg, bb}, float32(optA), false)

			if t >= rightClickT {
				rp := timeline.Clamp01((t - rightClickT) / 0.85)
				rad := float32(16 + rp*180)
				ra := float32((1 - rp) * 0.72)
				p.Border(ui.Rect{
					X: rightRect.X + rightRect.W/2 - rad,
					Y: rightRect.Y + rightRect.H/2 - rad*0.28,
					W: rad * 2,
					H: rad * 0.56,
				}, s.RGBA(255, 226, 214, ra), 2.0, rad*0.28)
			}

			drawCentered(p, "好好道别", s.Of(s.Font(fontSans), s.FontSize(16.5), s.FontWeight(s.Medium), s.LetterSpacing(3.5)), rightRect.X+rightRect.W/2, rightRect.Y+11.5, rightRect.W-30, s.RGBA(248, 250, 255, float32(0.98*optA)))
		}

		// 4. 拟真白色棱形鼠标光标（四击急促按压 -> 空位无力僵停 -> 沉重滑向右框）
		if t >= 0.75 && t <= 9.8 {
			cx, cy, clickScale := computeCursor(t, hit1T, hit2T, hit3T, hit4T, shatterEndT, rightHoverT, rightClickT)
			curA := timeline.Smoothstep(0.75, 1.15, t) * (1 - timeline.Smoothstep(9.4, 9.8, t))
			drawCursor(p, cx, cy, float32(clickScale), float32(curA))
		}
	})
	ui.Effect(func() {
		f.Exact()
		box.Repaint()
	})
}

func dampedShake(dt, dur, amp, freq float64) float32 {
	if dt < 0 || dt > dur {
		return 0
	}
	decay := 1.0 - dt/dur
	return float32(math.Sin(dt*freq) * amp * decay * decay)
}

func clickBump(dt, dur, depth float64) float32 {
	if dt < 0 || dt > dur {
		return 0
	}
	return float32(math.Sin((dt/dur)*math.Pi) * depth)
}

// drawOptionCracks 按损坏阶段在左选项框内绘制递增的冷白冰晶裂纹。
func drawOptionCracks(p *ui.Painter, r ui.Rect, stage int, alpha float32) {
	// 确定性折线裂纹定义（相对框体归一化坐标 0..1）
	cracks := [][][2]float32{
		// Stage 1: 点击处向右上方、下方初裂 3 条
		{{0.54, 0.50}, {0.59, 0.34}, {0.66, 0.16}, {0.72, 0.0}},
		{{0.54, 0.50}, {0.48, 0.72}, {0.44, 1.0}},
		{{0.54, 0.50}, {0.63, 0.62}, {0.71, 0.78}},
		// Stage 2: 向左右两侧蔓延 4 条
		{{0.59, 0.34}, {0.46, 0.24}, {0.32, 0.12}, {0.22, 0.0}},
		{{0.48, 0.72}, {0.35, 0.68}, {0.21, 0.86}, {0.14, 1.0}},
		{{0.63, 0.62}, {0.78, 0.54}, {0.90, 0.38}, {1.0, 0.26}},
		{{0.32, 0.12}, {0.26, 0.42}, {0.16, 0.56}},
		// Stage 3: 爬满全框的密集细裂 6 条
		{{0.78, 0.54}, {0.86, 0.76}, {0.93, 1.0}},
		{{0.26, 0.42}, {0.11, 0.30}, {0.0, 0.22}},
		{{0.16, 0.56}, {0.06, 0.72}, {0.0, 0.84}},
		{{0.66, 0.16}, {0.79, 0.22}, {0.88, 0.0}},
		{{0.35, 0.68}, {0.42, 0.46}, {0.36, 0.26}},
		{{0.71, 0.78}, {0.64, 0.90}, {0.68, 1.0}},
	}
	limit := 3
	if stage == 2 {
		limit = 7
	} else if stage >= 3 {
		limit = len(cracks)
	}
	cGlow := s.RGBA(210, 232, 255, 0.32*alpha)
	cCore := s.RGBA(246, 251, 255, 0.88*alpha)
	for i := 0; i < limit; i++ {
		pts := cracks[i]
		var path ui.Path
		for j, pt := range pts {
			x := r.X + pt[0]*r.W
			y := r.Y + pt[1]*r.H
			if j == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		p.StrokePath(&path, 2.4, cGlow)
		p.StrokePath(&path, 0.95, cCore)
	}
}

// drawHoloFrame 绘制复刻 shot06 风格的多层柔光切角全息框 + 菱形节点。
func drawHoloFrame(p *ui.Painter, r ui.Rect, chamfer float32, fill s.Color, rgb [3]uint8, alpha float32, verticalDiamonds bool) {
	col := func(a float32) s.Color { return s.RGBA(rgb[0], rgb[1], rgb[2], a*alpha) }
	path := chamferRect(r.X, r.Y, r.W, r.H, chamfer)
	p.FillPath(path, fill)
	p.StrokePath(path, 5.5, col(0.14))
	p.StrokePath(path, 2.8, col(0.32))
	p.StrokePath(path, 1.2, col(0.92))

	if verticalDiamonds {
		drawDiamond(p, r.X+r.W/2, r.Y, 4.2, col(0.95))
		drawDiamond(p, r.X+r.W/2, r.Y+r.H, 4.2, col(0.95))
	} else {
		cy := r.Y + r.H/2
		drawDiamond(p, r.X, cy, 4.0, col(0.95))
		drawDiamond(p, r.X+r.W, cy, 4.0, col(0.95))
		p.Line(r.X+10, cy, r.X+22, cy, 1.0, col(0.55))
		p.Line(r.X+r.W-22, cy, r.X+r.W-10, cy, 1.0, col(0.55))
	}
}

func computeCursor(t, hit1T, hit2T, hit3T, hit4T, shatterEndT, rightHoverT, rightClickT float64) (x, y float32, scale float64) {
	sx, sy := 480.0, 448.0
	lx, ly := 282.0, 327.0
	rx, ry := 712.0, 330.0

	// 按下微缩触感
	pressAt := func(ht float64) float64 {
		if t >= ht && t < ht+0.18 {
			return 0.80
		}
		return 1.0
	}

	switch {
	case t < 1.65:
		p := timeline.EaseInOutCubic((t - 0.75) / 0.90)
		return float32(sx + (lx-sx)*p), float32(sy + (ly-sy)*p), 1.0
	case t < hit4T+0.20:
		// 在左框上方四连递进挣扎：随点击次数颤抖加剧并轻微偏移急点
		tremAmp := 1.2
		if t >= hit1T {
			tremAmp = 2.4
		}
		if t >= hit2T {
			tremAmp = 3.6
		}
		if t >= hit3T {
			tremAmp = 4.6
		}
		tx := math.Sin(t*34) * tremAmp
		ty := math.Cos(t*29) * (tremAmp * 0.6)
		sc := min(pressAt(hit1T), min(pressAt(hit2T), min(pressAt(hit3T), pressAt(hit4T))))
		return float32(lx + tx), float32(ly + ty), sc
	case t < shatterEndT:
		// 左框碎裂后，光标在空荡原位失力僵停、极缓微垂
		droop := timeline.EaseOutCubic((t-(hit4T+0.20))/(shatterEndT-(hit4T+0.20))) * 6.0
		return float32(lx), float32(ly + droop), 1.0
	case t < rightHoverT:
		// 带着沉重不舍的弧线缓慢滑向【好好道别】
		p := timeline.EaseInOutCubic((t - shatterEndT) / (rightHoverT - shatterEndT))
		arcY := math.Sin(p*math.Pi) * 26.0
		return float32(lx + (rx-lx)*p), float32((ly + 6.0) + (ry-(ly+6.0))*p + arcY), 1.0
	case t < rightClickT:
		return float32(rx), float32(ry), 1.0
	default:
		return float32(rx), float32(ry), 0.82
	}
}

func drawCursor(p *ui.Painter, x, y, sc, alpha float32) {
	if alpha <= 0.01 {
		return
	}
	var cur ui.Path
	cur.MoveTo(x, y)
	cur.LineTo(x, y+19*sc)
	cur.LineTo(x+5.2*sc, y+14.8*sc)
	cur.LineTo(x+9.2*sc, y+21.5*sc)
	cur.LineTo(x+12.0*sc, y+20.0*sc)
	cur.LineTo(x+8.2*sc, y+13.4*sc)
	cur.LineTo(x+14.5*sc, y+13.0*sc)
	cur.Close()
	p.StrokePath(&cur, 3.0, s.RGBA(12, 22, 42, 0.55*alpha))
	p.FillPath(&cur, s.RGBA(248, 251, 255, 0.96*alpha))
	p.StrokePath(&cur, 0.9, s.RGBA(168, 210, 255, 0.9*alpha))
}

// ==============================================================================
// M6-M7：2.35:1 电影宽银幕下黑边极简居中字幕
// ==============================================================================

// CinemaSubtitle 在下黑边内绝对居中绘制电影级双语告别字幕。
func CinemaSubtitle(f render.Frame, zh, jp string, startS, endS float64) {
	box := ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
	)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := f.Seconds()
		a := timeline.Smoothstep(startS, startS+0.45, t) * (1 - timeline.Smoothstep(endS-0.55, endS, t))
		if a <= 0.01 {
			return
		}
		drawCentered(p, zh, s.Of(s.Font(fontSerif), s.FontSize(17.5), s.FontWeight(s.Medium), s.LetterSpacing(2.0)), 480, 486, 840, s.RGBA(246, 248, 252, float32(0.96*a)))
		drawCentered(p, jp, s.Of(s.Font(fontSans), s.FontSize(10.5), s.LetterSpacing(1.0)), 480, 513, 840, s.RGBA(182, 196, 218, float32(0.70*a)))
	})
	ui.Effect(func() {
		f.Exact()
		box.Repaint()
	})
}

// ==============================================================================
// M8：片尾暗蓝余韵落版（绝对居中 + 朱红细线缓缓褪为银白）
// ==============================================================================

// EndCardOverlay 在 end_card_v01 上呈现居中主标题、朱红细线褪色与存档完结印记。
func EndCardOverlay(f render.Frame) {
	box := ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
	)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := f.Seconds() // M8 相对秒 [0 .. 5.0s]
		in := timeline.Smoothstep(0.45, 1.75, t)
		out := 1.0 - timeline.Smoothstep(4.2, 4.95, t)
		a := in * out
		if a <= 0.005 {
			return
		}

		// 绝对居中英文主标题
		drawCentered(p, "LAST LAYER OF COLOR", s.Of(s.Font(fontSerif), s.FontSize(34), s.FontWeight(400), s.LetterSpacing(7.5)), 480, 214, 880, s.RGBA(242, 246, 252, float32(0.96*a)))

		// 居中朱红细线 -> 2.7s..4.0s 缓缓褪为银白
		lineW := float32(200 * timeline.EaseOutCubic(timeline.Smoothstep(0.85, 1.95, t)))
		desat := timeline.Smoothstep(2.7, 4.0, t)
		cr := uint8(232 + (238-232)*desat)
		cg := uint8(76 + (242-76)*desat)
		cb := uint8(43 + (248-43)*desat)
		p.Line(480-lineW/2, 270, 480+lineW/2, 270, 1.4, s.RGBA(cr, cg, cb, float32(0.92*a)))
		drawDiamond(p, 480, 270, 3.4, s.RGBA(cr, cg, cb, float32(0.96*a)))

		// 绝对居中中文副标题
		subA := timeline.Smoothstep(1.15, 2.15, t) * out
		drawCentered(p, "最后一层色彩", s.Of(s.Font(fontSerif), s.FontSize(16.5), s.LetterSpacing(6.5)), 480, 288, 600, s.RGBA(210, 222, 240, float32(0.88*subA)))

		// 绝对居中底部存档完结印记
		tagA := timeline.Smoothstep(1.75, 2.55, t) * out
		drawCentered(p, "[  SAVE_04  ·  COMPLETED  ]", s.Of(s.Font(fontMono), s.FontSize(10.5), s.LetterSpacing(2.5)), 480, 474, 500, s.RGBA(154, 174, 204, float32(0.68*tagA)))
	})
	ui.Effect(func() {
		f.Exact()
		box.Repaint()
	})
}

// ==============================================================================
// 矢量几何辅助函数
// ==============================================================================

func chamferRect(x, y, w, h, c float32) *ui.Path {
	var p ui.Path
	p.MoveTo(x+c, y)
	p.LineTo(x+w-c, y)
	p.LineTo(x+w, y+c)
	p.LineTo(x+w, y+h-c)
	p.LineTo(x+w-c, y+h)
	p.LineTo(x+c, y+h)
	p.LineTo(x, y+h-c)
	p.LineTo(x, y+c)
	p.Close()
	return &p
}

func tagPath(x, y, w, h, slant float32) *ui.Path {
	var p ui.Path
	p.MoveTo(x+6, y)
	p.LineTo(x+w-slant, y)
	p.LineTo(x+w, y+h)
	p.LineTo(x, y+h)
	p.LineTo(x, y+6)
	p.Close()
	return &p
}

func drawDiamond(p *ui.Painter, cx, cy, r float32, c s.Color) {
	var path ui.Path
	path.MoveTo(cx, cy-r)
	path.LineTo(cx+r, cy)
	path.LineTo(cx, cy+r)
	path.LineTo(cx-r, cy)
	path.Close()
	p.FillPath(&path, c)
}

func drawShardPoly(p *ui.Painter, cx, cy, sz, ang float32, c s.Color) {
	ca, sa := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
	pts := [4][2]float32{
		{-sz * 0.6, -sz * 0.3},
		{sz * 0.7, -sz * 0.5},
		{sz * 0.4, sz * 0.6},
		{-sz * 0.5, sz * 0.4},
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
	p.FillPath(&path, c)
}

func uiHash(n uint32) float64 {
	n = (n ^ 61) ^ (n >> 16)
	n += n << 3
	n ^= n >> 4
	n *= 0x27d4eb2d
	n ^= n >> 15
	return float64(n&0x00ffffff) / float64(0x01000000)
}
