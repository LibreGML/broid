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


def tap_rid(xml, rid):
    m = re.search(rf'resource-id="{re.escape(rid)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    call("shell", "input", "tap", str(x), str(y))
    print("tap", rid, x, y)
    return True


def switch_state(xml, rid):
    m = re.search(
        rf'resource-id="{re.escape(rid)}"[^>]*checked="(true|false)"',
        xml,
    )
    return None if not m else (m.group(1) == "true")


call("shell", "am", "force-stop", "ge.mo.lin")
call("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3)
xml = dump()
tap_text(xml, "我的")
time.sleep(1.5)
xml = dump()
tap_rid(xml, "ge.mo.lin:id/settingsEntry")
time.sleep(1.2)
xml = dump()
tap_text(xml, "隐私设置")
time.sleep(2.2)
xml = dump()
print("privacy", texts(xml))
before = {
    "block": switch_state(xml, "ge.mo.lin:id/switchBlockShare"),
    "auto": switch_state(xml, "ge.mo.lin:id/switchAutoReply"),
}
print("before", before)
# toggle block share on
tap_rid(xml, "ge.mo.lin:id/switchBlockShare")
time.sleep(2.0)
xml = dump()
after_block = switch_state(xml, "ge.mo.lin:id/switchBlockShare")
print("after_block", after_block)
# prepare auto reply text then enable
tap_rid(xml, "ge.mo.lin:id/autoReplyInput")
time.sleep(0.3)
call("shell", "input", "keyevent", "123")  # move end
call("shell", "input", "text", "autoreply_ok")
time.sleep(0.5)
tap_rid(xml, "ge.mo.lin:id/switchAutoReply")
time.sleep(1.5)
tap_text(xml, "保存文案")
time.sleep(1.8)
xml = dump()
after_auto = switch_state(xml, "ge.mo.lin:id/switchAutoReply")
print("after_auto", after_auto)
print("PRIVACY_TOGGLE_OK", after_block is True and after_auto is True)
raise SystemExit(0 if after_block and after_auto else 2)
