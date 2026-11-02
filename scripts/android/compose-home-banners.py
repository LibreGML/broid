# -*- coding: utf-8 -*-
"""Compose home hot banners: keep original bright pastel colors; crisp white titles."""
from PIL import Image, ImageDraw, ImageFont, ImageFilter
import os
import shutil

ASSETS = r"C:\Users\17786\.cursor\projects\c-Users-17786-Test\assets"
ORIG = r"C:\Users\17786\Test\evidence\2026-10-27\home-hot-banners\orig"
OUT = r"C:\Users\17786\Test\ugb-android\app\src\main\res\drawable-xxhdpi"
FONT_BOLD = r"C:\Windows\Fonts\msyhbd.ttc"
FONT_REG = r"C:\Windows\Fonts\msyh.ttc"


def load_font(path, size):
    try:
        return ImageFont.truetype(path, size=size, index=0)
    except TypeError:
        return ImageFont.truetype(path, size=size)


def text_size(draw, text, font):
    box = draw.textbbox((0, 0), text, font=font)
    return box[2] - box[0], box[3] - box[1]


def fit_cover(img, size):
    tw, th = size
    iw, ih = img.size
    scale = max(tw / iw, th / ih)
    nw, nh = int(iw * scale + 0.5), int(ih * scale + 0.5)
    img = img.resize((nw, nh), Image.Resampling.LANCZOS)
    left = (nw - tw) // 2
    top = (nh - th) // 2
    return img.crop((left, top, left + tw, top + th))


def draw_title_fresh(base, xy, text, font, shadow_rgb=(120, 80, 160)):
    """Original-style: bright card + white title + soft tinted shadow (no dark scrim)."""
    shadow = Image.new("RGBA", base.size, (0, 0, 0, 0))
    sd = ImageDraw.Draw(shadow)
    # soft colored drop shadow only — keeps pastel look
    for dx, dy, a in ((0, 3, 70), (1, 4, 50), (0, 2, 40)):
        sd.text(
            (xy[0] + dx, xy[1] + dy),
            text,
            font=font,
            fill=(shadow_rgb[0], shadow_rgb[1], shadow_rgb[2], a),
        )
    shadow = shadow.filter(ImageFilter.GaussianBlur(1.6))
    base.alpha_composite(shadow)
    d = ImageDraw.Draw(base)
    # thin lilac stroke for edge definition on light pink, then solid white
    d.text(
        xy,
        text,
        font=font,
        fill=(255, 255, 255, 255),
        stroke_width=2,
        stroke_fill=(180, 140, 210, 90),
    )
    d.text(xy, text, font=font, fill=(255, 255, 255, 255))


def save_jpg(img, path, quality=93):
    rgb = Image.new("RGB", img.size, (255, 255, 255))
    if img.mode == "RGBA":
        rgb.paste(img, mask=img.split()[-1])
    else:
        rgb.paste(img)
    rgb.save(path, "JPEG", quality=quality, optimize=True, progressive=True)
    print("saved", path, rgb.size)


def compose_feature():
    # bright pastel storefront bg — no dark overlay
    bg = Image.open(os.path.join(ASSETS, "home_hot_feature_bg.jpg")).convert("RGBA")
    # nudge icon slightly upward so bottom text sits on still-light pastel
    feat = fit_cover(bg, (900, 900))
    feat = feat.crop((18, 0, 882, 864))  # 864x864, slight up bias
    if feat.size != (864, 864):
        feat = feat.resize((864, 864), Image.Resampling.LANCZOS)

    d = ImageDraw.Draw(feat)
    title_f = load_font(FONT_BOLD, 88)
    sub_f = load_font(FONT_REG, 36)
    title = "周边商城"
    sub = "发现附近好物"
    tw, th = text_size(d, title, title_f)
    sw, _ = text_size(d, sub, sub_f)
    tx = (feat.width - tw) // 2
    ty = feat.height - 200
    sx = (feat.width - sw) // 2
    sy = ty + th + 8
    draw_title_fresh(feat, (tx, ty), title, title_f, shadow_rgb=(140, 90, 180))
    draw_title_fresh(feat, (sx, sy), sub, sub_f, shadow_rgb=(140, 90, 180))
    save_jpg(feat, os.path.join(OUT, "home_hot_feature.jpg"))
    feat.save(os.path.join(ASSETS, "home_hot_feature_preview.png"))


def restore_match_song():
    # exact original bright pastel cards (already have clear titles)
    shutil.copyfile(
        os.path.join(ORIG, "match_head.jpg"),
        os.path.join(OUT, "home_hot_match.jpg"),
    )
    shutil.copyfile(
        os.path.join(ORIG, "song_head.jpg"),
        os.path.join(OUT, "home_hot_song.jpg"),
    )
    print("restored home_hot_match.jpg / home_hot_song.jpg from originals")


def main():
    compose_feature()
    restore_match_song()
    print("done")


if __name__ == "__main__":
    main()
