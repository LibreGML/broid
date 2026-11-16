#!/usr/bin/env python3
import re, subprocess, time
from pathlib import Path

S = "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_nav.xml")
PEERS = ["波哥", "大叔的外表小鲜肉的心"]


def call(*a):
    return subprocess.call(["adb", "-s", S, *a])


def out(*a):
    return subprocess.check_output(["adb", "-s", S, *a], stderr=subprocess.STDOUT).decode("utf-8", "ignore")


def dump():
    call("shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml")
    call("pull", "/sdcard/ui.xml", str(UI))
    return UI.read_text("utf-8")


def texts(xml):
    return [t for t in re.findall(r'text="([^"]*)"', xml) if t]


def tap_text(xml, text):
    m = re.search(rf'text="{re.escape(text)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    call("shell", "input", "tap", str(x), str(y))
    print("tap", text, x, y)
    return True


call("shell", "am", "force-stop", "ge.mo.lin")
call("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3)
xml = dump()
tap_text(xml, "消息")
time.sleep(2)

found = False
for _ in range(8):
    xml = dump()
    ts = texts(xml)
    print("scan", [t for t in ts if t in PEERS or "波" in t or "大叔" in t])
    for peer in PEERS:
        if tap_text(xml, peer):
            found = True
            break
    if found:
        break
    # swipe up conversation list
    call("shell", "input", "swipe", "360", "900", "360", "400", "300")
    time.sleep(0.8)

if not found:
    print("PEER_NOT_IN_LIST", texts(dump())[:50])
    raise SystemExit(3)

time.sleep(3)
wg = out("shell", "dumpsys", "window")
secure = False
for block in wg.split("Window{"):
    if "ChatActivity" in block and "FLAG_SECURE" in block:
        secure = True
        break
xml = dump()
print("chat_texts", texts(xml)[:25])
print("FLAG_SECURE", secure)
# Also try long-press first bubble center to open menu and ensure 转发 absent is soft-check
raise SystemExit(0 if secure else 2)
