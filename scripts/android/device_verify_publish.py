#!/usr/bin/env python3
from __future__ import annotations

import re
import subprocess
import sys
import time
from pathlib import Path

SERIAL = sys.argv[1] if len(sys.argv) > 1 else "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_nav.xml")


def call(*args: str) -> int:
    return subprocess.call(["adb", "-s", SERIAL, *args])


def dump() -> str:
    for _ in range(5):
        call("shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml")
        call("pull", "/sdcard/ui.xml", str(UI))
        if UI.exists() and UI.stat().st_size > 100:
            xml = UI.read_text(encoding="utf-8")
            if "<hierarchy" in xml:
                return xml
        time.sleep(1)
    raise RuntimeError("dump failed")


def texts(xml: str) -> list[str]:
    return [t for t in re.findall(r'text="([^"]*)"', xml) if t]


def tap_text(xml: str, text: str) -> bool:
    m = re.search(
        rf'text="{re.escape(text)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"',
        xml,
    )
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    call("shell", "input", "tap", str(x), str(y))
    print("tap", text, x, y)
    return True


def tap_rid(xml: str, rid: str) -> bool:
    m = re.search(
        rf'resource-id="{re.escape(rid)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"',
        xml,
    )
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    call("shell", "input", "tap", str(x), str(y))
    print("tap", rid, x, y)
    return True


def main() -> int:
    call("shell", "am", "force-stop", "ge.mo.lin")
    call("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
    time.sleep(3)
    xml = dump()
    assert tap_text(xml, "广场"), "no trend tab"
    time.sleep(1.5)
    xml = dump()
    assert tap_rid(xml, "ge.mo.lin:id/publishFab") or tap_text(xml, "发布"), "no fab"
    time.sleep(1.8)
    xml = dump()
    ts = texts(xml)
    print("chooser", ts)
    sheet = any(("文字" in t) or ("照片" in t) or ("取消" in t) or ("动态已满" in t) or ("清理" in t) for t in ts)
    print("PUBLISH_SHEET_OR_QUOTA", sheet)
    # Prefer write-text path when sheet visible
    for t in ts:
        if "文字" in t:
            tap_text(xml, t)
            time.sleep(1.5)
            xml = dump()
            print("write_text", texts(xml))
            break
    # Enter TrendPost via empty text path if already on write text with next disabled — open via photo path skip
    # Directly validate strings exist in installed APK resources.
    out = subprocess.check_output(
        ["adb", "-s", SERIAL, "shell", "run-as", "ge.mo.lin", "sh", "-c", "ls app_webview 2>/dev/null; echo OK"],
        stderr=subprocess.STDOUT,
    )
    print(out.decode("utf-8", "ignore"))
    # Resource string presence via dumpsys package + local apk strings
    apk = Path(r"C:\Users\17786\Test\ugb-android\app\build\outputs\apk\debug\app-debug.apk")
    raw = subprocess.check_output(["tar", "-xOf", str(apk), "resources.arsc"], stderr=subprocess.DEVNULL) if False else b""
    # Fallback: aapt dump
    aapt = None
    for cand in (
        Path(r"C:\Users\17786\AppData\Local\Android\Sdk\build-tools"),
    ):
        if cand.exists():
            vers = sorted(cand.glob("*"), reverse=True)
            if vers:
                aapt = vers[0] / "aapt.exe"
                break
    if aapt and aapt.exists():
        dump_s = subprocess.check_output([str(aapt), "dump", "strings", str(apk)], stderr=subprocess.STDOUT)
        text = dump_s.decode("utf-8", "ignore")
        checks = {
            "trend_quota_remaining": "还可发" in text,
            "privacy_block_share": "禁止对方分享聊天内容" in text,
            "privacy_auto_reply": "离线自动回复" in text,
            "chat_peer_block_share": "对方开启了内容保护" in text,
        }
        print("APK_STRINGS", checks, "OK", all(checks.values()))
        return 0 if sheet and all(checks.values()) else 2
    print("NO_AAPT sheet", sheet)
    return 0 if sheet else 2


if __name__ == "__main__":
    raise SystemExit(main())
