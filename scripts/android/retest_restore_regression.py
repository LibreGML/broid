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
    return True


def tap_rid(xml, rid):
    m = re.search(rf'resource-id="{re.escape(rid)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    sh("shell", "input", "tap", str(x), str(y))
    return True


sh("shell", "am", "force-stop", "ge.mo.lin")
sh("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3.5)

# 1) publish sheet available again for restored VIP
xml = dump()
tap_text(xml, "广场")
time.sleep(1.5)
xml = dump()
for _ in range(4):
    tap_rid(xml, "ge.mo.lin:id/publishFab") or tap_text(xml, "发布")
    time.sleep(2)
    xml = dump()
    ts = texts(xml)
    if "写文字" in ts:
        print("PASS_SHEET_AFTER_RESTORE True")
        tap_text(xml, "写文字")
        break
else:
    print("FAIL_SHEET", texts(xml))
    raise SystemExit(2)
time.sleep(1.2)
xml = dump()
tap_rid(xml, "ge.mo.lin:id/contentInput")
sh("shell", "input", "text", "restoredVipOk")
time.sleep(0.5)
xml = dump()
tap_text(xml, "下一步")
time.sleep(2.5)
xml = dump()
ts = texts(xml)
print("post", [t for t in ts if "会员" in t or "还可" in t or "清理" in t or "已满" in t])
print("PASS_UNLIMITED", any("会员无限" in t for t in ts))

# 2) privacy still intact
sh("shell", "input", "keyevent", "4")
time.sleep(0.5)
sh("shell", "input", "keyevent", "4")
time.sleep(0.5)
xml = dump()
tap_text(xml, "我的")
time.sleep(1.4)
xml = dump()
tap_rid(xml, "ge.mo.lin:id/settingsEntry")
time.sleep(1)
xml = dump()
tap_text(xml, "隐私设置")
time.sleep(2)
xml = dump()
block = re.search(r'resource-id="ge.mo.lin:id/switchBlockShare"[^>]*checked="(true|false)"', xml)
auto = re.search(r'resource-id="ge.mo.lin:id/switchAutoReply"[^>]*checked="(true|false)"', xml)
print("block", block.group(1) if block else None, "auto", auto.group(1) if auto else None)
print("PASS_PRIVACY", block and block.group(1) == "true" and auto and auto.group(1) == "true")
print("text_has", "adbAutoReplyOK" in texts(xml))
raise SystemExit(0)
