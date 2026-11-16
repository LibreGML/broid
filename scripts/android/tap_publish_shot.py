#!/usr/bin/env python3
import re, subprocess, time
from pathlib import Path

S = "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_nav.xml")
SHOT = Path(r"C:\Users\17786\Test\publish_fab.png")


def call(*a):
    return subprocess.call(["adb", "-s", S, *a])


def dump():
    call("shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml")
    call("pull", "/sdcard/ui.xml", str(UI))
    return UI.read_text("utf-8")


xml = dump()
m = re.search(r'text="广场"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
call("shell", "input", "tap", str((int(m.group(1)) + int(m.group(3))) // 2), str((int(m.group(2)) + int(m.group(4))) // 2))
time.sleep(1.5)
xml = dump()
m = re.search(r'resource-id="ge.mo.lin:id/publishFab"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
print("fab bounds", m.groups() if m else None)
# also print clickable attrs
for mm in re.finditer(r'resource-id="ge.mo.lin:id/publishFab"[^>]*>', xml):
    print(mm.group(0)[:300])
x = (int(m.group(1)) + int(m.group(3))) // 2
y = (int(m.group(2)) + int(m.group(4))) // 2
call("shell", "input", "tap", str(x), str(y))
time.sleep(2.5)
call("shell", "screencap", "-p", "/sdcard/publish_fab.png")
call("pull", "/sdcard/publish_fab.png", str(SHOT))
xml = dump()
print("texts", [t for t in re.findall(r'text="([^"]*)"', xml) if t])
print("shot", SHOT, SHOT.stat().st_size if SHOT.exists() else 0)
