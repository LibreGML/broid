#!/usr/bin/env python3
import re, subprocess, time
from pathlib import Path

S = "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_full_test.xml")


def sh(*a):
    return subprocess.call(["adb", "-s", S, *a])


def dump(compressed=True):
    if compressed:
        sh("shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml")
    else:
        sh("shell", "uiautomator", "dump", "/sdcard/ui.xml")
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


sh("logcat", "-c")
sh("shell", "am", "force-stop", "ge.mo.lin")
sh("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3.5)
xml = dump()
tap_text(xml, "消息")
time.sleep(1.8)
for _ in range(8):
    xml = dump()
    if tap_text(xml, "波哥"):
        break
    sh("shell", "input", "swipe", "360", "900", "360", "400", "300")
    time.sleep(0.6)
time.sleep(3)

# Send a plain text message first so we have a reliable own bubble to long-press
xml = dump()
tap_text(xml, "请输入消息...") or True
# focus input by rid
m = re.search(r'resource-id="ge.mo.lin:id/messageInput"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
if m:
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    sh("shell", "input", "tap", str(x), str(y))
    print("focus input", x, y)
time.sleep(0.3)
sh("shell", "input", "text", "forwardGateCheck")
time.sleep(0.4)
xml = dump()
tap_text(xml, "发送")
time.sleep(2.5)
xml = dump()
print("after_send", [t for t in texts(xml) if "forward" in t.lower() or "Gate" in t or t == "forwardGateCheck"])

# Find the new message
target = None
for m in re.finditer(r'text="forwardGateCheck"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml):
    x1, y1, x2, y2 = map(int, m.groups())
    target = ((x1 + x2) // 2, (y1 + y2) // 2)
    break
if not target:
    print("FAIL no sent bubble")
    raise SystemExit(2)
x, y = target
print("longpress sent bubble", x, y)
# press and hold using two-step: down via swipe duration
sh("shell", "input", "swipe", str(x), str(y), str(x), str(y), "2000")
time.sleep(1.0)
xml = dump(compressed=False)
ts = texts(xml)
print("menu_texts", ts)
print("classes", sorted(set(re.findall(r'class="([^"]+)"', xml)))[:20])
forward = any(t == "转发" for t in ts)
menu = any(t in ("复制", "删除", "多选", "引用") for t in ts)
print("PASS_MENU", menu, "FORWARD", forward, "PASS_HIDDEN", menu and not forward)

# Also verify via log if we add later; for now try 多选 path
if menu and tap_text(xml, "多选"):
    time.sleep(1)
    xml = dump()
    present = 'resource-id="ge.mo.lin:id/multiSelectForward"' in xml
    print("MULTI_FORWARD_PRESENT", present)
    print("PASS_MULTI", not present)

raise SystemExit(0 if (menu and not forward) else 2)
