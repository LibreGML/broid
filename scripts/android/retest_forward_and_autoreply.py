#!/usr/bin/env python3
"""Retest: auto-reply save persistence + forward hidden in message menu."""
from __future__ import annotations

import re
import subprocess
import time
from pathlib import Path

S = "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_full_test.xml")


def sh(*a):
    return subprocess.call(["adb", "-s", S, *a])


def out(*a):
    return subprocess.check_output(["adb", "-s", S, *a], stderr=subprocess.STDOUT).decode("utf-8", "ignore")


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


def tap_rid(xml, rid):
    m = re.search(rf'resource-id="{re.escape(rid)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    sh("shell", "input", "tap", str(x), str(y))
    print("tap", rid, x, y)
    return True


def long_press(x, y, ms=1200):
    # Use sendevent-like via swipe with duration
    sh("shell", "input", "touchscreen", "swipe", str(x), str(y), str(x), str(y), str(ms))


print("=== auto-reply save ===")
sh("logcat", "-c")
sh("shell", "am", "force-stop", "ge.mo.lin")
sh("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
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
# Focus input and replace text via select-all style: tap, move home, many dels, type
tap_rid(xml, "ge.mo.lin:id/autoReplyInput")
time.sleep(0.4)
sh("shell", "input", "keyevent", "KEYCODE_MOVE_END")
for _ in range(40):
    sh("shell", "input", "keyevent", "KEYCODE_DEL")
time.sleep(0.2)
# Use a text without underscore for adb reliability
sh("shell", "input", "text", "adbAutoReplyOK")
time.sleep(0.6)
xml = dump()
print("input_texts", [t for t in texts(xml) if "adb" in t.lower() or "Auto" in t or "自动" in t])
# ensure switch on
m = re.search(r'resource-id="ge.mo.lin:id/switchAutoReply"[^>]*checked="(true|false)"', xml)
print("switch_before_save", m.group(1) if m else None)
if m and m.group(1) != "true":
    tap_rid(xml, "ge.mo.lin:id/switchAutoReply")
    time.sleep(2)
xml = dump()
tap_text(xml, "保存文案")
time.sleep(2.5)
# expect tip 保存文案 shown briefly; dump page
xml = dump()
print("after_save_texts", texts(xml)[-20:])
logs = out("logcat", "-d", "-t", "200")
for ln in logs.splitlines():
    if any(k in ln for k in ("auto-reply", "auto_reply", "VipAuto", "UgbTip", "HttpException", "402", "VALIDATION")):
        print("LOG", ln)

print("\n=== forward menu on protected peer ===")
sh("shell", "input", "keyevent", "4")
time.sleep(0.6)
sh("shell", "input", "keyevent", "4")
time.sleep(0.6)
xml = dump()
tap_text(xml, "消息")
time.sleep(1.5)
for _ in range(8):
    xml = dump()
    if tap_text(xml, "波哥"):
        break
    sh("shell", "input", "swipe", "360", "900", "360", "400", "300")
    time.sleep(0.6)
time.sleep(3)
xml = dump()
# Prefer short plain messages
candidates = []
for t in texts(xml):
    if t in ("请输入消息...", "发送", "波哥", "离线", "在线", "已编辑"):
        continue
    if re.search(r"\d{1,2}:\d{2}|昨天|刚刚|\d{1,2}-\d{1,2}", t):
        continue
    if len(t) > 40:
        continue
    m = re.search(rf'text="{re.escape(t)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        continue
    x1, y1, x2, y2 = map(int, m.groups())
    if 200 < y1 < 950 and (y2 - y1) < 220 and (x2 - x1) > 40:
        candidates.append((t, (x1 + x2) // 2, (y1 + y2) // 2))
print("candidates", candidates[:8])
menu_ok = False
forward_shown = None
for t, x, y in candidates[:5]:
    print("longpress", t, x, y)
    long_press(x, y, 1400)
    time.sleep(1.3)
    xml = dump()
    ts = texts(xml)
    print("menu", [i for i in ts if len(i) <= 10][:25])
    if any(i in ("复制", "删除", "多选", "引用") for i in ts):
        menu_ok = True
        forward_shown = any(i == "转发" for i in ts)
        print("FORWARD_SHOWN", forward_shown)
        sh("shell", "input", "keyevent", "4")
        break
    sh("shell", "input", "keyevent", "4")
    time.sleep(0.4)

print("RESULT_MENU_OK", menu_ok, "FORWARD_SHOWN", forward_shown)
print("PASS_FORWARD_HIDDEN", menu_ok and forward_shown is False)
