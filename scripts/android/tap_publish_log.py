#!/usr/bin/env python3
import re, subprocess, time
from pathlib import Path

S = "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_nav.xml")


def call(*a):
    return subprocess.call(["adb", "-s", S, *a])


def dump():
    call("shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml")
    call("pull", "/sdcard/ui.xml", str(UI))
    return UI.read_text("utf-8")


def tap_text(xml, text):
    m = re.search(rf'text="{re.escape(text)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    call("shell", "input", "tap", str(x), str(y))
    print("tap", text, x, y)


def tap_rid(xml, rid):
    m = re.search(rf'resource-id="{re.escape(rid)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    call("shell", "input", "tap", str(x), str(y))
    print("tap", rid, x, y)


call("logcat", "-c")
call("shell", "am", "force-stop", "ge.mo.lin")
call("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(4)
xml = dump()
tap_text(xml, "广场")
time.sleep(2)
xml = dump()
tap_rid(xml, "ge.mo.lin:id/publishFab")
time.sleep(4)
xml = dump()
print("AFTER", [t for t in re.findall(r'text="([^"]*)"', xml) if t])
out = subprocess.check_output(["adb", "-s", S, "logcat", "-d", "-t", "400"], stderr=subprocess.STDOUT)
text = out.decode("utf-8", "ignore")
keys = ("quota", "TrendQuota", "OkHttp", "UNAUTHORIZED", "trends/", "vip/", "HttpException", "网络", "UgbTip", "BottomSheet", "publish")
for line in text.splitlines():
    if any(k.lower() in line.lower() for k in keys):
        print(line)
