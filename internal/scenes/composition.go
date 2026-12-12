// [INPUT]: 依赖 github.com/egoist/mygo/plugins/render、style、ui 与 internal/timeline、media、fx、ui
// [OUTPUT]: 提供完整的 68s 拟 Galgame 概念短片 render.Composition（含 M0-M8 分镜、转场与多轨音频混音）
// [POS]: internal/scenes 的总编排器，将时间轴、媒体资产、特效与矢量 UI 组装为可执行视频合成
// [PROTOCOL]: 变更时更新此头部，然后检查 AGENTS.md
package scenes

import (
	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"

	"last-layer-of-color/internal/fx"
	"last-layer-of-color/internal/media"
	"last-layer-of-color/internal/timeline"
	galui "last-layer-of-color/internal/ui"
)

// ==============================================================================
// 总合成编排（1920x1080 · 60fps · 68s）
// ==============================================================================

// Build 构建完整概念短片合成。fps 允许在草稿预览时降低（默认 60）。
func Build(m *media.Pack, fps int) render.Composition {
	if fps <= 0 {
		fps = timeline.FPS
	}
	totalFrames := int(timeline.TotalS * float64(fps))

	return render.Composition{
		Width:      timeline.Width,
		Height:     timeline.Height,
		FPS:        float64(fps),
		Frames:     totalFrames,
		Scale:      timeline.Scale,
		Dark:       true,
		Background: s.RGB(6, 9, 18),
		View: func(f render.Frame) {
			// 全局音频轨道挂载（在根视图按精确毫秒时间戳挂载）
			mountAudio(f, m, fps)

			// 辅助函数：将全局秒区间映射为当前 fps 帧区间
			seq := func(startS, endS float64, fn func(f render.Frame)) {
				from := int(startS * float64(fps))
				count := int(endS*float64(fps)) - from
				if count <= 0 {
					return
				}
				f.Sequence(from, count, fn)
			}

			// M0 · 黑板读档（0.0 - 4.5s）
			seq(0.0, 4.7, func(f render.Frame) { sceneM0Boot(f, m) })

			// M1 · 推门入场 -> 教室回眸（4.5 - 13.5s）
			seq(4.5, 13.7, func(f render.Frame) { sceneM1Classroom(f, m) })

			// M2 · 俯拍旧照 -> 手持褪色合影（13.5 - 22.0s）
			seq(13.5, 22.2, func(f render.Frame) { sceneM2Photo(f, m) })

			// M3 · 教室白蚀 -> 首次水彩消融点题（22.0 - 31.8s）
			seq(22.0, 32.0, func(f render.Frame) { sceneM3FirstFade(f, m) })

			// M4 · 走廊剥落 -> 线稿伸手呼唤（31.8 - 38.8s）
			seq(31.8, 39.0, func(f render.Frame) { sceneM4Corridor(f, m) })

			// M5 · 系统悬浮双选与左框碎裂 Meta 高潮（38.8 - 49.5s）
			seq(38.8, 49.7, func(f render.Frame) { sceneM5Choice(f, m) })

			// M6 · 2.35:1 电影宽银幕逆光触碰（49.5 - 57.5s）
			seq(49.5, 57.7, func(f render.Frame) { sceneM6LastTouch(f, m) })

			// M7 · 纯白归零与素描纸片飘散（57.5 - 63.0s）
			seq(57.5, 63.3, func(f render.Frame) { sceneM7WhiteOut(f, m) })

			// M8 · 暗蓝余韵片尾落版（63.0 - 68.0s）
			seq(63.0, 68.0, func(f render.Frame) { sceneM8EndCard(f, m) })
		},
	}
}

// ==============================================================================
// 多轨音频精确挂载与动态包络混音
// ==============================================================================

func mountAudio(f render.Frame, m *media.Pack, fps int) {
	// 1. 6 句 Rin 日语配音按实测时间轴精准触发
	for i, cue := range timeline.Voices {
		if i >= len(m.Voices) || m.Voices[i] == nil {
			continue
		}
		snd := m.Voices[i]
		from := int(cue.Start * float64(fps))
		count := int((cue.Dur + 0.35) * float64(fps))
		f.Sequence(from, count, func(sf render.Frame) {
			sf.Audio(snd, render.AudioOptions{Volume: 1.0})
		})
	}

	// 2. BGM+SFX 融合音轨（Seed Audio 1.5 已自带 M5 音乐抽空与精准点击/碎裂音效，此处仅做轻柔人声闪避与首尾淡入淡出）
	if m.BGM != nil {
		f.Audio(m.BGM, render.AudioOptions{
			VolumeFunc: func() float64 {
				t := f.Seconds()
				env := timeline.Smoothstep(0.0, 0.4, t) * (1.0 - timeline.Smoothstep(65.8, 67.6, t))
				// M5（38.8 - 49.5s）保留完整音效动态，确保 43.0s 失效碎裂与 48.1s 水晶点击晶莹清晰
				m5Boost := 1.0 + 0.16*timeline.Smoothstep(38.8, 39.5, t)*(1.0-timeline.Smoothstep(49.2, 50.0, t))
				// 人声发声时柔和闪避（smooth ducking），让 Rin 气声稳居 C 位
				voiceDuck := 1.0
				for _, cue := range timeline.Voices {
					in := timeline.Smoothstep(cue.Start-0.35, cue.Start, t)
					out := 1.0 - timeline.Smoothstep(cue.Start+cue.Dur, cue.Start+cue.Dur+0.45, t)
					d := in * out
					if d > 0 {
						voiceDuck = min(voiceDuck, 1.0-0.34*d)
					}
				}
				return 0.80 * env * m5Boost * voiceDuck
			},
		})
	}

	// 3. M5 四击递进拒按与崩裂专属 SFX（与 40.70s/41.55s/42.15s/42.95s 帧级精确咬合）
	m5Cues := []struct {
		startS float64
		durS   float64
		vol    float64
	}{
		{40.70, 0.92, 0.92}, // 第 1 击：清脆鼠标点击 + 闷哑拒按锁定双音
		{41.55, 1.12, 0.96}, // 第 2 击：急促点击 + 电子失真拒按 + 玻璃初裂
		{42.15, 1.55, 1.00}, // 第 3 击：重按卡死低鸣 + 密集冰晶裂纹蔓延
		{42.95, 2.45, 1.00}, // 第 4 击：彻底崩断碎裂 + 纸片微尘飘散（与原轨 43.0s 风铃无缝叠合）
	}
	for i, c := range m5Cues {
		if i >= len(m.M5RejectSFX) || m.M5RejectSFX[i] == nil {
			continue
		}
		snd := m.M5RejectSFX[i]
		vol := c.vol
		from := int(c.startS * float64(fps))
		count := int(c.durS * float64(fps))
		f.Sequence(from, count, func(sf render.Frame) {
			sf.Audio(snd, render.AudioOptions{Volume: vol})
		})
	}

	// 4. 通用额外 SFX 轨道（可选）
	if m.SFX != nil {
		f.Audio(m.SFX, render.AudioOptions{
			VolumeFunc: func() float64 {
				t := f.Seconds()
				return 0.78 * (1.0 - timeline.Smoothstep(66.0, 67.8, t))
			},
		})
	}
}

// ==============================================================================
// M0 – M8 独立分镜视图实现
// ==============================================================================

func sceneM0Boot(f render.Frame, m *media.Pack) {
	fx.KenBurns(f, m.Blackboard, fx.Motion{
		ScaleFrom: 1.02, ScaleTo: 1.07, XFrom: 0, XTo: -8, YFrom: 0, YTo: -4,
		FadeInS: 0.6, FadeOutS: 0.5,
	})
	fx.Vignette(0.45)
	fx.DustParticles(f, fx.DustConfig{
		Count: 28, Seed: 101, Color: [3]uint8{215, 228, 245}, BaseAlpha: 0.32,
		DriftX: 8, DriftY: -6, MinSize: 1.5, MaxSize: 3.5,
	})
	fx.ScanlineGlitch(f, func(t float64) float64 {
		if t > 2.95 && t < 3.35 {
			return 0.55
		}
		return 0.08
	})
	galui.BlackboardBootOverlay(f)
}

func sceneM1Classroom(f render.Frame, m *media.Pack) {
	// 0.0 - 3.3s：推门入场（shot02）
	f.Sequence(0, int(3.4*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.Shot02DoorEntry, fx.Motion{
			ScaleFrom: 1.02, ScaleTo: 1.08, XFrom: 8, XTo: -6, YFrom: 2, YTo: -2,
			FadeInS: 0.5, FadeOutS: 0.6,
		})
	})
	// 2.8 - 9.2s：教室独坐回眸（shot01）
	f.Sequence(int(2.8*f.FPS), int(6.4*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.Shot01Classroom, fx.Motion{
			ScaleFrom: 1.05, ScaleTo: 1.01, XFrom: -14, XTo: 6, YFrom: 0, YTo: 0,
			FadeInS: 0.65, FadeOutS: 0.5,
		})
	})
	fx.Vignette(0.32)
	fx.DustParticles(f, fx.DustConfig{
		Count: 36, Seed: 202, Color: [3]uint8{255, 228, 206}, BaseAlpha: 0.36,
		DriftX: 12, DriftY: 7, MinSize: 1.5, MaxSize: 4.0,
	})

	// 0.3 - 3.1s：男主无声独白框
	f.Sequence(int(0.3*f.FPS), int(2.9*f.FPS), func(sf render.Frame) {
		galui.DialogueBox(sf, galui.DialogueOpts{
			TextZH:    "推开门的那一秒，夕阳还停在最后一次关机的黄昏里。",
			TypeStart: 0.25, TypeDur: 1.65, FadeIn: 0.35, FadeOut: 0.35,
		})
	})
	// 3.35 - 9.0s：Rin 语音 #1（全片 8.0s = 相对 3.5s）
	f.Sequence(int(3.35*f.FPS), int(5.65*f.FPS), func(sf render.Frame) {
		cue := timeline.Voices[0]
		galui.DialogueBox(sf, galui.DialogueOpts{
			SpeakerZH: "凛", SpeakerEN: "RIN",
			TextZH: cue.ZH, TextJP: cue.JP,
			TypeStart: 0.15, TypeDur: 3.4, FadeIn: 0.25, FadeOut: 0.4,
		})
	})
}

func sceneM2Photo(f render.Frame, m *media.Pack) {
	// 0.0 - 2.3s：桌上旧照特写
	f.Sequence(0, int(2.4*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.OldPhoto, fx.Motion{
			ScaleFrom: 1.08, ScaleTo: 1.02, XFrom: 0, XTo: 0, YFrom: 12, YTo: -6,
			FadeInS: 0.45, FadeOutS: 0.55,
		})
	})
	// 1.85 - 8.7s：手持褪色合影（shot03）
	f.Sequence(int(1.85*f.FPS), int(6.85*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.Shot03Photo, fx.Motion{
			ScaleFrom: 1.01, ScaleTo: 1.07, XFrom: 8, XTo: -10, YFrom: 4, YTo: -4,
			FadeInS: 0.55, FadeOutS: 0.45,
		})
	})
	fx.Vignette(0.30)
	galui.ArchiveBadge(f, "CG_ARCHIVE // 04  [CORRUPTED]")

	// Rin 语音 #2（全片 15.0s = 相对 1.5s）
	f.Sequence(int(1.3*f.FPS), int(7.2*f.FPS), func(sf render.Frame) {
		cue := timeline.Voices[1]
		galui.DialogueBox(sf, galui.DialogueOpts{
			SpeakerZH: "凛", SpeakerEN: "RIN",
			TextZH: cue.ZH, TextJP: cue.JP,
			TypeStart: 0.20, TypeDur: 4.5, FadeIn: 0.30, FadeOut: 0.45,
		})
	})
}

func sceneM3FirstFade(f render.Frame, m *media.Pack) {
	// 0.0 - 1.5s：教室白蚀闪切
	f.Sequence(0, int(1.6*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.ClassroomDissolve, fx.Motion{
			ScaleFrom: 1.06, ScaleTo: 1.01, XFrom: -10, XTo: 6,
			FadeInS: 0.25, FadeOutS: 0.45,
		})
	})
	// 1.15 - 10.0s：首次水彩消融特写（shot04）
	f.Sequence(int(1.15*f.FPS), int(8.85*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.Shot04FirstFade, fx.Motion{
			ScaleFrom: 1.01, ScaleTo: 1.08, XFrom: 0, XTo: -10, YFrom: 4, YTo: -8,
			FadeInS: 0.45, FadeOutS: 0.45,
		})
	})
	// 向右飘散的白色水彩/纸屑消融粒子
	fx.DustParticles(f, fx.DustConfig{
		Count: 54, Seed: 303, Color: [3]uint8{246, 250, 255}, BaseAlpha: 0.62,
		DriftX: 46, DriftY: -14, MinSize: 2.5, MaxSize: 7.5, Diamond: true,
	})
	fx.ScanlineGlitch(f, func(t float64) float64 {
		if t < 1.3 || (t > 4.6 && t < 5.2) {
			return 0.45
		}
		return 0.06
	})

	// Rin 语音 #3（全片 23.6s = 相对 1.6s），UI 出现首次崩坏（Decay 0.15 -> 0.55）
	f.Sequence(int(1.4*f.FPS), int(8.4*f.FPS), func(sf render.Frame) {
		cue := timeline.Voices[2]
		galui.DialogueBox(sf, galui.DialogueOpts{
			SpeakerZH: "凛", SpeakerEN: "RIN",
			TextZH: cue.ZH, TextJP: cue.JP,
			TypeStart: 0.20, TypeDur: 5.8, FadeIn: 0.30, FadeOut: 0.45,
			DecayFn: func(t float64) float64 {
				return 0.12 + 0.46*timeline.Smoothstep(1.5, 6.8, t)
			},
		})
	})
}

func sceneM4Corridor(f render.Frame, m *media.Pack) {
	// 0.0 - 1.3s：冷蓝走廊
	f.Sequence(0, int(1.4*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.CorridorClean, fx.Motion{
			ScaleFrom: 1.00, ScaleTo: 1.07, FadeInS: 0.25, FadeOutS: 0.45,
		})
	})
	// 0.95 - 7.2s：走廊白蚀伸手（shot05_v03）
	f.Sequence(int(0.95*f.FPS), int(6.25*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.Shot05Corridor, fx.Motion{
			ScaleFrom: 1.01, ScaleTo: 1.09, YFrom: 6, YTo: -6,
			FadeInS: 0.45, FadeOutS: 0.45,
		})
	})
	// 白蚀瞬间柔和白闪
	fx.FlashOverlay(f, 255, 255, 255, func(t float64) float64 {
		return 0.65 * timeline.Smoothstep(0.7, 1.05, t) * (1 - timeline.Smoothstep(1.05, 1.65, t))
	})
	fx.DustParticles(f, fx.DustConfig{
		Count: 44, Seed: 404, Color: [3]uint8{255, 255, 255}, BaseAlpha: 0.55,
		DriftX: 22, DriftY: -20, MinSize: 2.0, MaxSize: 6.0, Diamond: true,
	})

	// Rin 语音 #4（全片 33.3s = 相对 1.5s），UI 框体彻底碎散剥落仅留居中悬浮白字（Decay 0.6 -> 1.0）
	f.Sequence(int(1.2*f.FPS), int(5.8*f.FPS), func(sf render.Frame) {
		cue := timeline.Voices[3]
		galui.DialogueBox(sf, galui.DialogueOpts{
			SpeakerZH: "凛", SpeakerEN: "RIN",
			TextZH: cue.ZH, TextJP: cue.JP,
			TypeStart: 0.30, TypeDur: 3.6, FadeIn: 0.30, FadeOut: 0.50,
			DecayFn: func(t float64) float64 {
				return 0.60 + 0.40*timeline.Smoothstep(0.0, 1.1, t)
			},
		})
	})
}

func sceneM5Choice(f render.Frame, m *media.Pack) {
	// 使用纯净黄昏教室底图 + 原生矢量全息三框，让左框碎裂后 100% 露出干净课桌零补丁痕迹
	fx.KenBurns(f, m.ClassroomClean, fx.Motion{
		ScaleFrom: 1.00, ScaleTo: 1.025, FadeInS: 0.45, FadeOutS: 0.25,
	})
	fx.DustParticles(f, fx.DustConfig{
		Count: 24, Seed: 505, Color: [3]uint8{186, 218, 255}, BaseAlpha: 0.28,
		DriftX: 6, DriftY: -8, MinSize: 1.5, MaxSize: 3.2,
	})
	galui.ChoiceMetaOverlay(f)

	// 9.35s 按下【好好道别】后轰然绽放温柔纯白强光转入 M6！
	fx.FlashOverlay(f, 255, 255, 255, func(t float64) float64 {
		return timeline.Smoothstep(9.35, 10.45, t)
	})
}

func sceneM6LastTouch(f render.Frame, m *media.Pack) {
	fx.KenBurns(f, m.Shot07LastTouch, fx.Motion{
		ScaleFrom: 1.02, ScaleTo: 1.07, XFrom: -12, XTo: 10, YFrom: 4, YTo: -4,
		FadeInS: 0.2, FadeOutS: 0.65,
	})
	// 承接 M5 的纯白强光柔和散去
	fx.FlashOverlay(f, 255, 255, 255, func(t float64) float64 {
		return 1.0 - timeline.Smoothstep(0.0, 1.15, t)
	})
	fx.DustParticles(f, fx.DustConfig{
		Count: 38, Seed: 606, Color: [3]uint8{255, 240, 232}, BaseAlpha: 0.48,
		DriftX: 16, DriftY: -12, MinSize: 2.0, MaxSize: 5.5,
	})
	// 优雅推入 2.35:1 电影宽银幕黑边
	fx.Letterbox(f, func(t float64) float64 {
		return timeline.EaseOutCubic(timeline.Smoothstep(0.0, 1.2, t))
	})
	// Rin 语音 #5（全片 51.0s = 相对 1.5s）
	cue := timeline.Voices[4]
	galui.CinemaSubtitle(f, cue.ZH, cue.JP, 1.35, 7.2)
}

func sceneM7WhiteOut(f render.Frame, m *media.Pack) {
	// 0.0 - 4.3s：shot08 剪影消散
	f.Sequence(0, int(4.4*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.Shot08FinalSpace, fx.Motion{
			ScaleFrom: 1.05, ScaleTo: 1.00, YFrom: -4, YTo: 4,
			FadeInS: 0.6, FadeOutS: 1.1,
		})
	})
	// 3.3 - 5.8s：彻底溶入纯净白空间（white_space）
	f.Sequence(int(3.3*f.FPS), int(2.5*f.FPS), func(sf render.Frame) {
		fx.KenBurns(sf, m.WhiteSpace, fx.Motion{
			ScaleFrom: 1.04, ScaleTo: 1.00, FadeInS: 1.0, FadeOutS: 0.6,
		})
	})
	fx.DustParticles(f, fx.DustConfig{
		Count: 48, Seed: 707, Color: [3]uint8{225, 232, 245}, BaseAlpha: 0.55,
		DriftX: 28, DriftY: -16, MinSize: 2.5, MaxSize: 8.0, Diamond: true,
	})
	fx.Letterbox(f, func(t float64) float64 {
		return 1.0 - timeline.Smoothstep(4.6, 5.45, t)
	})
	// Rin 语音 #6（全片 58.8s = 相对 1.3s）
	cue := timeline.Voices[5]
	galui.CinemaSubtitle(f, cue.ZH, cue.JP, 1.15, 4.4)
	// 末尾向深色片尾柔和压暗衔接
	fx.FlashOverlay(f, 8, 12, 22, func(t float64) float64 {
		return timeline.Smoothstep(4.8, 5.6, t)
	})
}

func sceneM8EndCard(f render.Frame, m *media.Pack) {
	fx.KenBurns(f, m.EndCard, fx.Motion{
		ScaleFrom: 1.03, ScaleTo: 1.00, FadeInS: 0.7, FadeOutS: 0.4,
	})
	fx.DustParticles(f, fx.DustConfig{
		Count: 22, Seed: 808, Color: [3]uint8{180, 204, 235}, BaseAlpha: 0.25,
		DriftX: 6, DriftY: -5, MinSize: 1.5, MaxSize: 3.0,
	})
	galui.EndCardOverlay(f)
}
