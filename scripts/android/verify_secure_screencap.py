#!/usr/bin/env python3
import re, subprocess, time, struct, zlib
from pathlib import Path

S = "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_nav.xml")
SHOT = Path(r"C:\Users\17786\Test\chat_secure.png")


def call(*a):
    return subprocess.call(["adb", "-s", S, *a])


def dump():
    call("shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml")
    call("pull", "/sdcard/ui.xml", str(UI))
    return UI.read_text("utf-8")


def tap_text(xml, text):
    m = re.search(rf'text="{re.escape(text)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    call("shell", "input", "tap", str(x), str(y))
    return True


def png_is_mostly_black(path: Path) -> bool:
    data = path.read_bytes()
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        return False
    # crude: many secure screenshots are tiny or solid black; check mean of IDAT samples roughly via file heuristic
    # Prefer PIL if present
    try:
        from PIL import Image
        import statistics
        im = Image.open(path).convert("RGB")
        # sample 200 pixels
        w, h = im.size
        vals = []
        for i in range(20):
            for j in range(10):
                x = int((i + 0.5) * w / 20)
                y = int((j + 0.5) * h / 10)
                vals.append(sum(im.getpixel((x, y))) / 3)
        mean = statistics.mean(vals)
        print("mean_luma", mean, "size", w, h)
        return mean < 5.0
    except Exception as e:
        print("pil_fail", e, "bytes", path.stat().st_size)
        return path.stat().st_size < 8000


call("shell", "am", "force-stop", "ge.mo.lin")
call("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3)
xml = dump()
tap_text(xml, "消息")
time.sleep(1.5)
for _ in range(6):
    xml = dump()
    if tap_text(xml, "波哥"):
        break
    call("shell", "input", "swipe", "360", "900", "360", "400", "300")
    time.sleep(0.7)
time.sleep(4)
call("shell", "screencap", "-p", "/sdcard/chat_secure.png")
call("pull", "/sdcard/chat_secure.png", str(SHOT))
black = png_is_mostly_black(SHOT)
print("SCREEN_BLACK", black, "file", SHOT.stat().st_size)
# Also dump flags via service call
flags = subprocess.check_output(
    ["adb", "-s", S, "shell", "dumpsys", "window", "windows"],
    stderr=subprocess.STDOUT,
).decode("utf-8", "ignore")
# Android 15 may use mViewVisibility; look for secure surface
idx = flags.find("ChatActivity")
print("snippet", flags[idx:idx+800].replace("\n", " | ") if idx >= 0 else "no chat")
raise SystemExit(0 if black else 2)
