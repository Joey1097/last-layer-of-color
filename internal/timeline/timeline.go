// [INPUT]: 无外部业务依赖，仅使用标准库 math 与 unicode/utf8
// [OUTPUT]: 提供全片帧率常量、M0-M8 秒级/帧级时间表、6 句实测 Rin 日语语音时间戳及逐字打字机工具
// [POS]: internal/timeline 的唯一时间真相源，被 scenes、ui 与 cmd/render 共同读取
// [PROTOCOL]: 变更时更新此头部，然后检查 AGENTS.md
package timeline

import (
	"math"
	"unicode/utf8"
)

// ==============================================================================
// 全局画布与时间轴常量
// ==============================================================================

const (
	Width   = 1920
	Height  = 1080
	Scale   = 2
	DipW    = Width / Scale  // 960 DIP
	DipH    = Height / Scale // 540 DIP
	FPS     = 60
	TotalS  = 68.0
	TotalF  = int(TotalS * FPS) // 4080 frames
)

// Sec 将秒数转换为精确帧号。
func Sec(s float64) int {
	return int(math.Round(s * FPS))
}

// Span 描述一个片段的起止时间（单位：秒）。
type Span struct {
	Start float64
	End   float64
}

func (sp Span) From() int  { return Sec(sp.Start) }
func (sp Span) Count() int { return Sec(sp.End) - Sec(sp.Start) }
func (sp Span) Dur() float64 {
	return sp.End - sp.Start
}

// ==============================================================================
// M0-M8 九幕黄金节拍表（与实测 6 句日语配音精确咬合）
// ==============================================================================

var (
	M0Boot      = Span{0.0, 4.5}   // 黑板系统读档
	M1DoorRoom  = Span{4.5, 13.5}  // 推门入场 -> 教室回眸 (voice_01: 8.0-12.65s)
	M2OldPhoto  = Span{13.5, 22.0} // 俯拍旧照 -> 手持合影 (voice_02: 15.0-20.90s)
	M3FirstFade = Span{22.0, 31.8} // 教室白蚀 -> 首次消融点题 (voice_03: 23.6-30.90s)
	M4Corridor  = Span{31.8, 38.8} // 走廊剥落 -> 线稿伸手 (voice_04: 33.3-37.85s)
	M5Choice    = Span{38.8, 49.5} // 悬浮双选 -> 光标点击与左框碎裂 (Meta 高潮)
	M6LastTouch = Span{49.5, 57.5} // 2.35:1 宽银幕逆光触碰 (voice_05: 51.0-55.90s)
	M7WhiteOut  = Span{57.5, 63.0} // 纯白归零与纸片飘散 (voice_06: 58.8-61.04s)
	M8EndCard   = Span{63.0, 68.0} // 暗蓝余韵片尾落版
)

// VoiceCue 描述一句 Rin 日语语音的精确时间与双语台词。
type VoiceCue struct {
	ID    int
	File  string
	Start float64 // 全片起始秒
	Dur   float64 // 实测音频秒数
	JP    string
	ZH    string
}

// Voices 保存 6 句经 ffprobe 实测时长锁定的日语语音节点。
var Voices = []VoiceCue{
	{
		ID:    1,
		File:  "audio/voice/voice_01.wav",
		Start: 8.00,
		Dur:   4.650,
		JP:    "……おかえり。ずっと、この夕方のままだったよ。",
		ZH:    "「……欢迎回来。这里一直，都停在这个黄昏里哦。」",
	},
	{
		ID:    2,
		File:  "audio/voice/voice_02.wav",
		Start: 15.00,
		Dur:   5.900,
		JP:    "みんなの顔も、声も……もう、白くほどけてしまった。",
		ZH:    "「大家的脸、还有声音……都已经一点点褪成白色了。」",
	},
	{
		ID:    3,
		File:  "audio/voice/voice_03.wav",
		Start: 23.60,
		Dur:   7.300,
		JP:    "それでも、この髪先の赤だけは……あなたに見つけてほしくて、残してたの。",
		ZH:    "「即便如此，唯独发梢这一抹红……为了让你还能认出我，我一直留到了最后。」",
	},
	{
		ID:    4,
		File:  "audio/voice/voice_04.wav",
		Start: 33.30,
		Dur:   4.550,
		JP:    "ねえ……今度は、ちゃんと終わらせてくれる？",
		ZH:    "「呐……这一次，能由你来好好画上句号吗？」",
	},
	{
		ID:    5,
		File:  "audio/voice/voice_05.wav",
		Start: 51.00,
		Dur:   4.900,
		JP:    "ありがとう。……これで、やっと明日へ行けるね。",
		ZH:    "「谢谢你。……这样一来，我终于能走向明天了呢。」",
	},
	{
		ID:    6,
		File:  "audio/voice/voice_06.wav",
		Start: 58.80,
		Dur:   2.240,
		JP:    "またね。",
		ZH:    "「再见啦。」",
	},
}

// ==============================================================================
// 缓动与打字机切片工具
// ==============================================================================

// Clamp01 将值限制在 [0, 1] 区间。
func Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// Smoothstep 返回三次平滑插值结果。
func Smoothstep(edge0, edge1, x float64) float64 {
	if edge1 == edge0 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := Clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

// EaseOutCubic 返回柔和减速曲线。
func EaseOutCubic(t float64) float64 {
	t = Clamp01(t)
	u := 1 - t
	return 1 - u*u*u
}

// EaseInOutCubic 返回电影级起落缓动曲线。
func EaseInOutCubic(t float64) float64 {
	t = Clamp01(t)
	if t < 0.5 {
		return 4 * t * t * t
	}
	u := -2*t + 2
	return 1 - (u*u*u)/2
}

// Typewriter 按进度 [0, 1] 逐字截断 UTF-8 字符串。
func Typewriter(text string, progress float64) string {
	p := Clamp01(progress)
	if p <= 0 {
		return ""
	}
	if p >= 1 {
		return text
	}
	total := utf8.RuneCountInString(text)
	n := int(math.Ceil(float64(total) * p))
	if n >= total {
		return text
	}
	idx := 0
	for i := range text {
		if idx == n {
			return text[:i]
		}
		idx++
	}
	return text
}
