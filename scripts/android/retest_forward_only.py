#!/usr/bin/env python3
import re, subprocess, time
from pathlib import Path

S = "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_full_test.xml")


def sh(*a):
    return subprocess.call(["adb", "-s", S, *a])


def dump():
    sh("shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml")
    sh("pull", "/sdcard/ui.xml", str(UI))
    return UI.read_text("utf-8")


def texts(xml):
    return [t for t in re.findall(r'text="([^"]*)"', xml) if t]


def tap_text(xml, text):
    m = re.search(rf'text="{re.escape(text)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    sh("shell", "input", "tap", str(x), str(y))
    print("tap", text, x, y)
    return True


sh("shell", "am", "force-stop", "ge.mo.lin")
sh("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3.5)
xml = dump()
assert tap_text(xml, "消息"), texts(xml)
time.sleep(1.8)
for _ in range(10):
    xml = dump()
    if tap_text(xml, "波哥"):
        break
    sh("shell", "input", "swipe", "360", "900", "360", "400", "300")
    time.sleep(0.6)
else:
    raise SystemExit("peer not found")
time.sleep(3.5)
xml = dump()
print("chat", texts(xml)[:30])

# Collect message bubble centers: prefer resource-id messageText if present
bubbles = []
for m in re.finditer(
    r'resource-id="ge.mo.lin:id/messageText"[^>]*text="([^"]*)"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"',
    xml,
):
    t, x1, y1, x2, y2 = m.group(1), *map(int, m.groups()[1:])
    if 180 < y1 < 1000:
        bubbles.append((t, (x1 + x2) // 2, (y1 + y2) // 2))
if not bubbles:
    for m in re.finditer(
        r'text="([^"]*)"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"',
        xml,
    ):
        t, x1, y1, x2, y2 = m.group(1), *map(int, m.groups()[1:])
        if t in ("请输入消息...", "发送", "波哥", "离线", "在线"):
            continue
        if re.search(r":\d{2}|昨天|刚刚|^\d{1,2}-\d{1,2}", t):
            continue
        if 200 < y1 < 900 and 30 < (y2 - y1) < 200 and (x2 - x1) > 60:
            bubbles.append((t[:20], (x1 + x2) // 2, (y1 + y2) // 2))

print("bubbles", bubbles[:10])
for t, x, y in bubbles[:6]:
    print("longpress", t, x, y)
    sh("shell", "input", "touchscreen", "swipe", str(x), str(y), str(x), str(y), "1500")
    time.sleep(1.4)
    xml = dump()
    ts = texts(xml)
    short = [i for i in ts if len(i) <= 8]
    print("menu", short[:30])
    if any(i in ("复制", "删除", "多选", "引用", "表情") for i in ts):
        forward = any(i == "转发" for i in ts)
        print("PASS_FORWARD_HIDDEN", not forward, "forward=", forward)
        # also try enter 多选 and check forward button visibility
        if tap_text(xml, "多选"):
            time.sleep(1.0)
            xml = dump()
            # multiSelectForward should be gone
            gone = 'resource-id="ge.mo.lin:id/multiSelectForward"' not in xml or re.search(
                r'resource-id="ge.mo.lin:id/multiSelectForward"[^>]*visibility="gone"|multiSelectForward"[^>]*visible="false"',
                xml,
            )
            # uiautomator usually omits gone views
            present = 'resource-id="ge.mo.lin:id/multiSelectForward"' in xml
            print("MULTI_FORWARD_PRESENT", present, "PASS_MULTI_HIDDEN", not present)
            print("multi_texts", texts(xml)[:20])
        raise SystemExit(0 if not forward else 2)
    sh("shell", "input", "keyevent", "4")
    time.sleep(0.5)

print("FAIL_NO_MENU")
raise SystemExit(2)
