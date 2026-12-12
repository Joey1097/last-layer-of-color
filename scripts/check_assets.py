#!/usr/bin/env python3
"""
[INPUT]: 读取工作区 assets/ 与 audio/ 目录下的全部媒体文件，依赖 Pillow 与 ffprobe
[OUTPUT]: 校验 16:9/1:1 分辨率、RGB 通道、槽位唯一性、无 .DS_Store 与 6 条日语干声 WAV 存在性
[POS]: scripts/ 的自动化资产门禁脚本，防止规格漂移与假透明黑边回归
[PROTOCOL]: 变更时更新此头部，然后检查 AGENTS.md
"""
import re
import struct
import sys
import wave
from pathlib import Path
from PIL import Image


def main() -> int:
    root = Path(__file__).resolve().parent.parent
    ds_files = list(root.rglob(".DS_Store"))
    if ds_files:
        print(f"FAIL: found .DS_Store files: {ds_files}")
        return 1

    pngs = sorted((root / "assets").rglob("*.png"))
    if len(pngs) != 30:
        print(f"FAIL: expected 30 PNG assets, found {len(pngs)}")
        return 1

    slots: dict[str, Path] = {}
    errors: list[str] = []

    for f in pngs:
        rel = f.relative_to(root).as_posix()
        slot = re.sub(r"_v\d+\.png$", "", rel)
        if slot in slots:
            errors.append(f"duplicate slot: {slots[slot]} vs {rel}")
        slots[slot] = f

        with Image.open(f) as im:
            w, h = im.size
            if rel.startswith(("assets/backgrounds/", "assets/keyframes/", "assets/props/blackboard/", "assets/props/ui/")):
                if (w, h) != (1536, 864):
                    errors.append(f"bad 16:9 size: {rel} -> {w}x{h}")
            elif rel.startswith(("assets/characters/", "assets/props/photo/")):
                if (w, h) != (1024, 1024):
                    errors.append(f"bad 1:1 size: {rel} -> {w}x{h}")
            if im.mode != "RGB":
                errors.append(f"non-RGB mode: {rel} -> {im.mode}")

    required_wavs = [
        root / "audio" / "voice" / f"voice_{idx:02d}.wav" for idx in range(1, 7)
    ] + [
        root / "audio" / "bgm" / "main_bgm.wav",
        root / "audio" / "sfx" / "m5_reject_01.wav",
        root / "audio" / "sfx" / "m5_reject_02.wav",
        root / "audio" / "sfx" / "m5_reject_03.wav",
        root / "audio" / "sfx" / "m5_shatter.wav",
    ]
    for vp in required_wavs:
        if not vp.exists():
            errors.append(f"missing audio track: {vp.relative_to(root)}")
            continue
        with wave.open(str(vp), "rb") as wf:
            frames = wf.readframes(wf.getnframes())
            samples = struct.unpack("<" + "h" * (len(frames) // 2), frames)
            peak = max(abs(x) for x in samples) if samples else 0
            if peak < 1500:
                errors.append(f"silent or near-silent audio track: {vp.relative_to(root)} (peak={peak})")

    if errors:
        for e in errors:
            print(f"FAIL: {e}")
        return 1

    print(f"OK: {len(pngs)} PNG assets and {len(required_wavs)} WAV audio tracks passed all checks.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
