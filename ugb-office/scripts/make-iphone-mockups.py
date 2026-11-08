"""Build realistic iPhone mockups from app screenshots (fast, numpy-free)."""
from __future__ import annotations

import math
import os
from PIL import Image, ImageDraw, ImageEnhance, ImageFilter

SCREEN_DIR = os.path.join(os.path.dirname(__file__), "..", "public", "assets", "screens")
OUT_DIR = os.path.join(os.path.dirname(__file__), "..", "public", "assets", "devices")
STUDIO = (244, 242, 238)


def lerp(a, b, t):
    return tuple(int(a[i] + (b[i] - a[i]) * t) for i in range(len(a)))


def rounded_mask(size, r):
    m = Image.new("L", size, 0)
    ImageDraw.Draw(m).rounded_rectangle((0, 0, size[0] - 1, size[1] - 1), radius=r, fill=255)
    return m


def titanium_body(size):
    """Fast vertical metal gradient + soft specular (no per-pixel Python loop)."""
    w, h = size
    # vertical base
    base = Image.new("RGB", (1, h))
    bp = base.load()
    for y in range(h):
        ty = y / max(h - 1, 1)
        bp[0, y] = lerp((64, 62, 58), (26, 26, 28), min(1.0, abs(ty - 0.42) * 1.55))
    base = base.resize((w, h), Image.Resampling.BILINEAR)

    # horizontal specular band
    spec = Image.new("L", (w, 1))
    sp = spec.load()
    for x in range(w):
        hx = x / max(w - 1, 1)
        sp[x, 0] = int(40 + 70 * math.sin(hx * math.pi))
    spec = spec.resize((w, h), Image.Resampling.BILINEAR)
    highlight = Image.new("RGB", (w, h), (255, 255, 255))
    base = Image.blend(base, highlight, 0.0)
    # mix specular via soft light approximation
    base = Image.composite(
        ImageEnhance.Brightness(base).enhance(1.18),
        base,
        spec.point(lambda v: max(0, v - 90)),
    )

    # edge chamfer using mask
    edge = Image.new("L", (w, h), 0)
    ed = ImageDraw.Draw(edge)
    ed.rounded_rectangle((0, 0, w - 1, h - 1), radius=86, outline=255, width=5)
    edge = edge.filter(ImageFilter.GaussianBlur(2))
    bright = ImageEnhance.Brightness(base).enhance(1.35)
    base = Image.composite(bright, base, edge)
    return base


def make_iphone(screen: Image.Image) -> Image.Image:
    disp_w = 860
    screen = screen.resize(
        (disp_w, int(screen.height * disp_w / screen.width)),
        Image.Resampling.LANCZOS,
    )
    screen = ImageEnhance.Sharpness(screen).enhance(1.07)
    screen = ImageEnhance.Contrast(screen).enhance(1.03)

    bezel = 11
    top = bezel + 8
    bottom = bezel + 8
    side = bezel
    fw = screen.width + side * 2
    fh = screen.height + top + bottom
    r_outer = 86
    r_screen = 64
    ox = 10

    phone = Image.new("RGBA", (fw + 20, fh), (0, 0, 0, 0))

    body = titanium_body((fw, fh)).convert("RGBA")
    body.putalpha(rounded_mask((fw, fh), r_outer))

    ring = Image.new("RGBA", (fw, fh), (0, 0, 0, 0))
    rd = ImageDraw.Draw(ring)
    rd.rounded_rectangle((1, 1, fw - 2, fh - 2), radius=r_outer - 1, outline=(190, 186, 178, 120), width=2)
    rd.rounded_rectangle((3, 3, fw - 4, fh - 4), radius=r_outer - 3, outline=(18, 18, 20, 170), width=1)
    body = Image.alpha_composite(body, ring)

    inset = Image.new("RGBA", (fw, fh), (0, 0, 0, 0))
    ImageDraw.Draw(inset).rounded_rectangle(
        (4, 4, fw - 5, fh - 5), radius=r_outer - 4, fill=(5, 5, 7, 255)
    )
    body = Image.alpha_composite(body, inset)
    phone.paste(body, (ox, 0), body)

    sx, sy = ox + side, top
    sm = rounded_mask(screen.size, r_screen)
    sr = screen.convert("RGBA")
    sr.putalpha(sm)
    phone.paste(sr, (sx, sy), sr)

    glass = Image.new("RGBA", phone.size, (0, 0, 0, 0))
    gd = ImageDraw.Draw(glass)
    gd.polygon(
        [
            (sx + 18, sy + 8),
            (sx + int(screen.width * 0.52), sy + 8),
            (sx + int(screen.width * 0.26), sy + int(screen.height * 0.4)),
            (sx + 18, sy + int(screen.height * 0.3)),
        ],
        fill=(255, 255, 255, 20),
    )
    glass = glass.filter(ImageFilter.GaussianBlur(12))
    phone = Image.alpha_composite(phone, glass)

    od = Image.new("RGBA", phone.size, (0, 0, 0, 0))
    d = ImageDraw.Draw(od)
    iw, ih = 130, 37
    icx = ox + fw // 2
    icy = sy + 21
    d.rounded_rectangle(
        (icx - iw // 2, icy - ih // 2, icx + iw // 2, icy + ih // 2),
        radius=ih // 2,
        fill=(0, 0, 0, 255),
    )
    d.rounded_rectangle((icx - 28, icy - 3, icx + 10, icy + 3), radius=2, fill=(28, 28, 32, 255))
    lx, ly = icx + 38, icy
    d.ellipse((lx - 10, ly - 10, lx + 10, ly + 10), fill=(12, 16, 28, 255))
    d.ellipse((lx - 6, ly - 6, lx + 6, ly + 6), fill=(35, 55, 95, 255))
    d.ellipse((lx - 2, ly - 3, lx + 2, ly + 1), fill=(120, 160, 210, 200))
    phone = Image.alpha_composite(phone, od)

    bd = ImageDraw.Draw(phone)
    bd.rounded_rectangle((2, 155, 9, 188), radius=2, fill=(92, 90, 86, 255))
    bd.rounded_rectangle((1, 220, 9, 295), radius=3, fill=(92, 90, 86, 255))
    bd.rounded_rectangle((1, 312, 9, 387), radius=3, fill=(92, 90, 86, 255))
    bd.rounded_rectangle((ox + fw + 2, 250, ox + fw + 10, 348), radius=3, fill=(92, 90, 86, 255))

    rim = Image.new("RGBA", phone.size, (0, 0, 0, 0))
    ImageDraw.Draw(rim).rounded_rectangle(
        (ox + 1, 2, ox + fw - 2, fh - 3), radius=r_outer, outline=(255, 255, 255, 42), width=1
    )
    return Image.alpha_composite(phone, rim)


def place_studio(phone: Image.Image) -> Image.Image:
    pw, ph = phone.size
    pad_x, pad_y = 96, 116
    cw, ch = pw + pad_x * 2, ph + pad_y * 2
    bg = Image.new("RGB", (cw, ch), STUDIO)
    light = Image.new("RGB", (cw, ch), STUDIO)
    ImageDraw.Draw(light).ellipse((cw // 2 - 460, 10, cw // 2 + 460, ch - 30), fill=(255, 255, 255))
    light = light.filter(ImageFilter.GaussianBlur(88))
    bg = Image.blend(bg, light, 0.5)
    base = bg.convert("RGBA")
    px, py = (cw - pw) // 2, (ch - ph) // 2

    ao = Image.new("RGBA", (cw, ch), (0, 0, 0, 0))
    ImageDraw.Draw(ao).ellipse((px + 56, py + ph - 48, px + pw - 56, py + ph + 52), fill=(0, 0, 0, 52))
    ao = ao.filter(ImageFilter.GaussianBlur(32))
    base = Image.alpha_composite(base, ao)

    sh = Image.new("RGBA", (cw, ch), (0, 0, 0, 0))
    m = phone.split()[-1]
    sp = Image.new("RGBA", phone.size, (0, 0, 0, 0))
    sp.putalpha(m.point(lambda a: int(a * 0.36)))
    sh.paste(sp, (px + 12, py + 24), sp)
    sh = sh.filter(ImageFilter.GaussianBlur(26))
    base = Image.alpha_composite(base, sh)
    base.paste(phone, (px, py), phone)
    return base


def case_card(phone: Image.Image) -> Image.Image:
    w, h = 1400, 920
    bg = Image.new("RGB", (w, h), STUDIO)
    for y in range(h):
        ImageDraw.Draw(bg).line([(0, y), (w, y)], fill=lerp(STUDIO, (232, 228, 240), y / h * 0.55))
    s = min((h - 90) / phone.height, (w * 0.36) / phone.width)
    ph = phone.resize((int(phone.width * s), int(phone.height * s)), Image.Resampling.LANCZOS)
    canvas = bg.convert("RGBA")
    px, py = (w - ph.width) // 2, (h - ph.height) // 2 + 6
    ao = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    ImageDraw.Draw(ao).ellipse(
        (px + 36, py + ph.height - 42, px + ph.width - 36, py + ph.height + 40), fill=(0, 0, 0, 52)
    )
    ao = ao.filter(ImageFilter.GaussianBlur(28))
    canvas = Image.alpha_composite(canvas, ao)
    sh = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    m = ph.split()[-1]
    sp = Image.new("RGBA", ph.size, (0, 0, 0, 0))
    sp.putalpha(m.point(lambda a: int(a * 0.3)))
    sh.paste(sp, (px + 10, py + 18), sp)
    sh = sh.filter(ImageFilter.GaussianBlur(20))
    canvas = Image.alpha_composite(canvas, sh)
    canvas.paste(ph, (px, py), ph)
    return canvas.convert("RGB")


def main():
    os.makedirs(OUT_DIR, exist_ok=True)
    names = [
        "home",
        "match",
        "messages",
        "chat",
        "about",
        "chat-themes",
        "chat-markdown",
        "chat-actions",
        "chat-gifts",
        "square-feed",
    ]
    phones: dict[str, Image.Image] = {}
    for name in names:
        path = os.path.join(SCREEN_DIR, f"{name}.jpg")
        if not os.path.exists(path):
            print("skip", name)
            continue
        phone = make_iphone(Image.open(path).convert("RGB"))
        phones[name] = phone
        place_studio(phone).convert("RGB").save(
            os.path.join(OUT_DIR, f"{name}-device.jpg"), quality=94, optimize=True
        )
        phone.save(os.path.join(OUT_DIR, f"{name}-device.png"))
        case_card(phone).save(os.path.join(OUT_DIR, f"{name}-case.jpg"), quality=93, optimize=True)
        print("ok", name, flush=True)

    # hero: themes + markdown + gifts
    order = [n for n in ("chat-themes", "chat-markdown", "chat-gifts") if n in phones]
    if len(order) == 3:
        W, H = 1920, 1080
        bg = Image.new("RGB", (W, H), STUDIO)
        for y in range(H):
            ImageDraw.Draw(bg).line([(0, y), (W, y)], fill=lerp(STUDIO, (236, 232, 246), y / H * 0.5))
        light = Image.new("RGB", (W, H), STUDIO)
        ImageDraw.Draw(light).ellipse((W // 2 - 500, 0, W // 2 + 500, 980), fill=(255, 255, 255))
        light = light.filter(ImageFilter.GaussianBlur(85))
        canvas = Image.blend(bg, light, 0.48).convert("RGBA")
        cx = [W * 0.22, W * 0.5, W * 0.78]
        heights = [840, 980, 840]
        rots = [7, 0, -7]
        for i, n in enumerate(order):
            p = phones[n]
            s = heights[i] / p.height
            p = p.resize((int(p.width * s), heights[i]), Image.Resampling.LANCZOS)
            if rots[i]:
                p = p.rotate(rots[i], resample=Image.Resampling.BICUBIC, expand=True)
            x = int(cx[i] - p.width / 2)
            y = int((H - p.height) / 2 + (12 if i != 1 else 0))
            sh = Image.new("RGBA", (W, H), (0, 0, 0, 0))
            m = p.split()[-1]
            sp = Image.new("RGBA", p.size, (0, 0, 0, 0))
            sp.putalpha(m.point(lambda a: int(a * 0.34)))
            sh.paste(sp, (x + 14, y + 26), sp)
            sh = sh.filter(ImageFilter.GaussianBlur(26))
            canvas = Image.alpha_composite(canvas, sh)
            canvas.paste(p, (x, y), p)
        canvas.convert("RGB").save(os.path.join(OUT_DIR, "hero-devices.jpg"), quality=94, optimize=True)
        print("hero done", flush=True)


if __name__ == "__main__":
    main()

