// [INPUT]: 依赖 github.com/egoist/mygo/ui、plugins/render、audio/mp3 与 internal/timeline
// [OUTPUT]: 提供全片只读图像 Bitmap 与多轨音频 Sound 预加载器（并发渲染安全）
// [POS]: internal/media 的唯一资产加载层，被 cmd/render 初始化并只读注入 internal/scenes
// [PROTOCOL]: 变更时更新此头部，然后检查 AGENTS.md
package media

import (
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/egoist/mygo/audio/mp3"
	"github.com/egoist/mygo/plugins/render"
	"github.com/egoist/mygo/ui"

	"last-layer-of-color/internal/timeline"
)

// ==============================================================================
// 只读媒体资产包
// ==============================================================================

// Pack 保存渲染前一次性解码完成的全部静态图像与音轨，供多核工作者安全并发读取。
type Pack struct {
	// 场景与关键帧位图
	Blackboard        *ui.Bitmap
	ClassroomClean    *ui.Bitmap
	Shot01Classroom   *ui.Bitmap
	Shot02DoorEntry   *ui.Bitmap
	OldPhoto          *ui.Bitmap
	Shot03Photo       *ui.Bitmap
	ClassroomDissolve *ui.Bitmap
	Shot04FirstFade   *ui.Bitmap
	CorridorClean     *ui.Bitmap
	Shot05Corridor    *ui.Bitmap
	Shot06ChoiceUI    *ui.Bitmap
	Shot07LastTouch   *ui.Bitmap
	Shot08FinalSpace  *ui.Bitmap
	WhiteSpace        *ui.Bitmap
	EndCard           *ui.Bitmap

	// 音频分轨（可选轨允许为 nil，方便先出参考视频再回流混音）
	Voices      []*render.Sound
	BGM         *render.Sound
	SFX         *render.Sound
	M5RejectSFX []*render.Sound // M5 四击递进拒绝与碎裂专属音效
}

// Load 从仓库根目录预加载全部图像和现有音频分轨。
func Load(root string, voiceOnly bool) (*Pack, error) {
	p := &Pack{}
	var err error

	loadImg := func(rel string) *ui.Bitmap {
		if err != nil {
			return nil
		}
		full := filepath.Join(root, rel)
		data, rerr := os.ReadFile(full)
		if rerr != nil {
			err = fmt.Errorf("read image %s: %w", rel, rerr)
			return nil
		}
		bm, derr := ui.DecodeBitmap(data)
		if derr != nil {
			err = fmt.Errorf("decode image %s: %w", rel, derr)
			return nil
		}
		return bm
	}

	p.Blackboard = loadImg("assets/props/blackboard/blackboard_v01.png")
	p.ClassroomClean = loadImg("assets/backgrounds/classroom/classroom_clean_v01.png")
	p.Shot01Classroom = loadImg("assets/keyframes/shot01_classroom_rin_v02.png")
	p.Shot02DoorEntry = loadImg("assets/keyframes/shot02_door_entry_v02.png")
	p.OldPhoto = loadImg("assets/props/photo/old_photo_v02.png")
	p.Shot03Photo = loadImg("assets/keyframes/shot03_photo_v03.png")
	p.ClassroomDissolve = loadImg("assets/backgrounds/classroom/classroom_dissolve_v01.png")
	p.Shot04FirstFade = loadImg("assets/keyframes/shot04_first_fade_v01.png")
	p.CorridorClean = loadImg("assets/backgrounds/corridor/corridor_clean_v01.png")
	p.Shot05Corridor = loadImg("assets/keyframes/shot05_dissolve_corridor_v03.png")
	p.Shot06ChoiceUI = loadImg("assets/keyframes/shot06_choice_ui_v01.png")
	p.Shot07LastTouch = loadImg("assets/keyframes/shot07_last_touch_v02.png")
	p.Shot08FinalSpace = loadImg("assets/keyframes/shot08_final_space_v01.png")
	p.WhiteSpace = loadImg("assets/backgrounds/white-space/white_space_v01.png")
	p.EndCard = loadImg("assets/props/ui/end_card_v01.png")
	if err != nil {
		return nil, err
	}

	// 加载 6 句 Rin 日语配音（必需）
	p.Voices = make([]*render.Sound, len(timeline.Voices))
	for i, cue := range timeline.Voices {
		full := filepath.Join(root, cue.File)
		snd, serr := render.OpenSound(full)
		if serr != nil {
			return nil, fmt.Errorf("open voice %s: %w", cue.File, serr)
		}
		p.Voices[i] = snd
	}

	if !voiceOnly {
		p.BGM = loadOptionalSound(root, "audio/bgm/main_bgm.wav", "audio/bgm/main_bgm.mp3")
		p.SFX = loadOptionalSound(root, "audio/sfx/main_sfx.wav", "audio/sfx/main_sfx.mp3")
		m5Files := []string{
			"audio/sfx/m5_reject_01.wav",
			"audio/sfx/m5_reject_02.wav",
			"audio/sfx/m5_reject_03.wav",
			"audio/sfx/m5_shatter.wav",
		}
		p.M5RejectSFX = make([]*render.Sound, len(m5Files))
		for i, rel := range m5Files {
			p.M5RejectSFX[i] = loadOptionalSound(root, rel)
		}
	}

	return p, nil
}

func loadOptionalSound(root string, candidates ...string) *render.Sound {
	for _, rel := range candidates {
		full := filepath.Join(root, rel)
		if _, err := os.Stat(full); err == nil {
			if snd, serr := render.OpenSound(full); serr == nil {
				return snd
			}
		}
	}
	return nil
}
