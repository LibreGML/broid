#!/usr/bin/env python3
import re, subprocess, time
from pathlib import Path

S = "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_nav.xml")


def call(*a):
    return subprocess.call(["adb", "-s", S, *a])


def out(*a):
    return subprocess.check_output(["adb", "-s", S, *a], stderr=subprocess.STDOUT).decode("utf-8", "ignore")


def dump():
    call("shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml")
    call("pull", "/sdcard/ui.xml", str(UI))
    return UI.read_text("utf-8")


def tap_text(xml, text):
    m = re.search(rf'text="{re.escape(text)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    call("shell", "input", "tap", str(x), str(y))


call("logcat", "-c")
call("shell", "am", "force-stop", "ge.mo.lin")
call("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3)
xml = dump()
tap_text(xml, "消息")
time.sleep(1.5)
for _ in range(5):
    xml = dump()
    if "波哥" in xml:
        tap_text(xml, "波哥")
        break
    call("shell", "input", "swipe", "360", "900", "360", "400", "300")
    time.sleep(0.7)
time.sleep(4)
logs = out("logcat", "-d", "-t", "500")
for line in logs.splitlines():
    if any(k in line for k in ("peer-privacy", "peerPrivacy", "blockShare", "FLAG_SECURE", "vip/peer", "HttpException", "401", "OkHttp")):
        print(line)
# window flags
wg = out("shell", "dumpsys", "window", "windows")
for block in wg.split("\n"):
    if "ChatActivity" in block or "FLAG_SECURE" in block or "mOrientation" in block:
        if "Chat" in block or "SECURE" in block:
            print("WIN", block[:240])
# LayoutParams
print("---")
focus = out("shell", "dumpsys", "activity", "activities")
for line in focus.splitlines():
    if "ChatActivity" in line:
        print(line[:240])
