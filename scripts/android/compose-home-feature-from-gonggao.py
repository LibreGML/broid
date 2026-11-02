# -*- coding: utf-8 -*-
"""公告同款配色底图 + 大气清晰「周边商城」标题（字距/行距拉开）。"""
from PIL import Image, ImageDraw, ImageFont, ImageFilter
import os

BASE = r"C:\Users\17786\.cursor\projects\c-Users-17786-Test\assets\home_hot_feature_gonggao_blank.jpg"
OUT = r"C:\Users\17786\Test\ugb-android\app\src\main\res\drawable-xxhdpi\home_hot_feature.jpg"
PREVIEW = r"C:\Users\17786\.cursor\projects\c-Users-17786-Test\assets\home_hot_feature_preview.png"
FONT_BOLD = r"C:\Windows\Fonts\msyhbd.ttc"
FONT_REG = r"C:\Windows\Fonts\msyh.ttc"


def load_font(path, size):
    try:
        return ImageFont.truetype(path, size=size, index=0)
    except TypeError:
        return ImageFont.truetype(path, size=size)


def glyph_box(font, ch):
    # tight ink box for one character
    b = font.getbbox(ch)
    return b[2] - b[0], b[3] - b[1]


def ink_bottom(font, text):
    """Baseline-relative bottom of ink when drawn at y=0 (accounts for descent)."""
    box = font.getbbox(text)
    return box[3]


def draw_spaced_text(base, xy, text, font, tracking, shadow_rgb=(110, 70, 150)):
    """White hero text with soft shadow + character tracking (大气字距)."""
    x0, y0 = xy
    shadow = Image.new("RGBA", base.size, (0, 0, 0, 0))
    sd = ImageDraw.Draw(shadow)
    x = x0
    for ch in text:
        w, _ = glyph_box(font, ch)
        for dx, dy, a in ((0, 5, 60), (2, 6, 40), (0, 3, 35)):
            sd.text((x + dx, y0 + dy), ch, font=font, fill=(shadow_rgb[0], shadow_rgb[1], shadow_rgb[2], a))
        x += w + tracking
    shadow = shadow.filter(ImageFilter.GaussianBlur(1.6))
    base.alpha_composite(shadow)
    d = ImageDraw.Draw(base)
    x = x0
    for ch in text:
        w, _ = glyph_box(font, ch)
        d.text((x, y0), ch, font=font, fill=(255, 255, 255, 255))
        x += w + tracking


def main():
    img = Image.open(BASE).convert("RGBA")
    if img.size != (1024, 1024):
        img = img.resize((1024, 1024), Image.Resampling.LANCZOS)

    # 1024 图缩到约 168dp 后，行距必须够大才不「贴在一起」
    title_f = load_font(FONT_BOLD, 128)
    sub_f = load_font(FONT_REG, 36)
    title = "周边商家"
    sub = "发现附近好物"
    title_tracking = 22
    sub_tracking = 12
    line_gap = 110

    title_h = ink_bottom(title_f, title)
    sub_h = ink_bottom(sub_f, sub)
    block_h = title_h + line_gap + sub_h
    # 左对齐；整块文案垂直落在画面光学中心略偏上（避开右下喇叭）
    pad_x = 72
    # 文案块垂直居中（略偏上 4%，给右下喇叭留呼吸）
    pad_y = int(img.height * 0.46 - block_h / 2)
    pad_y = max(200, min(pad_y, img.height - block_h - 220))
    sub_y = pad_y + title_h + line_gap

    draw_spaced_text(img, (pad_x, pad_y), title, title_f, title_tracking)
    draw_spaced_text(img, (pad_x, sub_y), sub, sub_f, sub_tracking)

    rgb = Image.new("RGB", img.size, (255, 255, 255))
    rgb.paste(img, mask=img.split()[-1])
    rgb.save(OUT, "JPEG", quality=94, optimize=True, progressive=True)
    img.save(PREVIEW)
    print(
        "saved",
        OUT,
        rgb.size,
        f"pad_y={pad_y} sub_y={sub_y} block_h={block_h} gap={line_gap}",
    )


if __name__ == "__main__":
    main()
