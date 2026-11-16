#!/usr/bin/env python3
import re, subprocess, time
from pathlib import Path

S = "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_full_test.xml")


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


def tap_rid(xml, rid):
    m = re.search(rf'resource-id="{re.escape(rid)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    call("shell", "input", "tap", str(x), str(y))


call("shell", "am", "force-stop", "ge.mo.lin")
call("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3.2)
xml = dump()
tap_text(xml, "我的")
time.sleep(1.5)
xml = dump()
tap_rid(xml, "ge.mo.lin:id/settingsEntry")
time.sleep(1.1)
xml = dump()
tap_text(xml, "隐私设置")
time.sleep(2.2)
xml = dump()
block = re.search(r'switchBlockShare"[^>]*checked="(true|false)"', xml)
auto = re.search(r'switchAutoReply"[^>]*checked="(true|false)"', xml)
print("block", None if not block else block.group(1))
print("auto", None if not auto else auto.group(1))
print("reply_text", "adbAutoReplyOK" in xml)
print(
    "PASS",
    bool(block and block.group(1) == "true" and auto and auto.group(1) == "true" and "adbAutoReplyOK" in xml),
)
