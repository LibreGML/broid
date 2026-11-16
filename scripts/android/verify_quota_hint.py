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


call("shell", "am", "force-stop", "ge.mo.lin")
call("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(3)
xml = dump()
tap_text(xml, "广场")
time.sleep(1.5)
xml = dump()
opened = False
for _ in range(5):
    tap_rid(xml, "ge.mo.lin:id/publishFab") or tap_text(xml, "发布")
    time.sleep(2.2)
    xml = dump()
    if "写文字" in texts(xml):
        tap_text(xml, "写文字")
        opened = True
        break
    print("retry_sheet", texts(xml)[-12:])
assert opened, "publish sheet missing"
time.sleep(1.5)
xml = dump()
print("write_page", texts(xml))
# focus input
tap_rid(xml, "ge.mo.lin:id/contentInput") or tap_text(xml, "写下你想说的…")
time.sleep(0.4)
# ASCII only for `input text`
call("shell", "input", "text", "helloquota")
time.sleep(0.8)
xml = dump()
print("after_type", texts(xml))
assert tap_text(xml, "下一步") or tap_rid(xml, "ge.mo.lin:id/nextButton"), texts(xml)
time.sleep(2.5)
xml = dump()
ts = texts(xml)
print("post_page", ts)
ok = any(("还可发" in t) or ("会员无限" in t) or ("需要清理" in t) for t in ts)
print("QUOTA_HINT_OK", ok)
print("has_quotaHint", 'resource-id="ge.mo.lin:id/quotaHint"' in xml)
# visibility might be gone if empty text before fetch — wait & redump
if not ok:
    time.sleep(2)
    xml = dump()
    ts = texts(xml)
    print("post_page2", ts)
    ok = any(("还可发" in t) or ("会员无限" in t) or ("需要清理" in t) for t in ts)
    print("QUOTA_HINT_OK2", ok, "rid", 'resource-id="ge.mo.lin:id/quotaHint"' in xml)
raise SystemExit(0 if ok else 2)
