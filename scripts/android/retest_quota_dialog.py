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


def tap_rid(xml, rid):
    m = re.search(rf'resource-id="{re.escape(rid)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    sh("shell", "input", "tap", str(x), str(y))
    print("tap", rid, x, y)
    return True


sh("shell", "am", "force-stop", "ge.mo.lin")
sh("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3.5)
xml = dump()
assert tap_text(xml, "广场")
time.sleep(1.5)
xml = dump()
for _ in range(5):
    tap_rid(xml, "ge.mo.lin:id/publishFab") or tap_text(xml, "发布")
    time.sleep(2.2)
    xml = dump()
    ts = texts(xml)
    print("sheet/dialog", ts)
    if any(k in "".join(ts) for k in ("动态已满", "需要清理", "开通会员", "去清理")):
        print("PASS_QUOTA_DIALOG True", ts)
        # dismiss
        if tap_text(xml, "取消") or tap_text(xml, "去清理") or tap_text(xml, "开通会员"):
            pass
        raise SystemExit(0)
    if "写文字" in ts or "照片/视频" in ts:
        print("FAIL_GOT_SHEET_NOT_DIALOG")
        raise SystemExit(2)
print("FAIL_NO_DIALOG")
raise SystemExit(2)
