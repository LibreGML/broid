#!/usr/bin/env python3
"""UI-drive VIP feature smoke checks on a connected device."""
from __future__ import annotations

import re
import subprocess
import sys
import time
from pathlib import Path

SERIAL = sys.argv[1] if len(sys.argv) > 1 else "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_nav.xml")


def sh(*args: str) -> bytes:
    return subprocess.check_output(["adb", "-s", SERIAL, *args], stderr=subprocess.STDOUT)


def dump() -> str:
    for _ in range(5):
        # uiautomator often exits 139 after a valid dump on this device.
        subprocess.call(["adb", "-s", SERIAL, "shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml"])
        subprocess.call(["adb", "-s", SERIAL, "pull", "/sdcard/ui.xml", str(UI)])
        if UI.exists() and UI.stat().st_size > 100:
            xml = UI.read_text(encoding="utf-8")
            if "<hierarchy" in xml:
                return xml
        time.sleep(1.2)
    raise RuntimeError("uiautomator dump failed")


def texts(xml: str) -> list[str]:
    return re.findall(r'text="([^"]*)"', xml)


def tap_text(xml: str, text: str) -> bool:
    pat = rf'text="{re.escape(text)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"'
    m = re.search(pat, xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    sh("shell", "input", "tap", str(x), str(y))
    print(f"tap text={text!r} @ {x},{y}")
    return True


def tap_rid(xml: str, rid: str) -> bool:
    pat = rf'resource-id="{re.escape(rid)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"'
    m = re.search(pat, xml)
    if not m:
        # attributes sometimes reorder
        pat2 = rf'resource-id="{re.escape(rid)}".*?bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"'
        m = re.search(pat2, xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    sh("shell", "input", "tap", str(x), str(y))
    print(f"tap rid={rid} @ {x},{y}")
    return True


def main() -> int:
    sh("shell", "am", "force-stop", "ge.mo.lin")
    sh("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
    time.sleep(3)

    xml = dump()
    visible = [t for t in texts(xml) if t]
    print("home_tail", visible[-12:])
    if not tap_text(xml, "我的"):
        print("FAIL: 我的 tab missing")
        return 1
    time.sleep(1.8)
    xml = dump()
    visible = [t for t in texts(xml) if t]
    print("mine", visible[:50])

    opened = (
        tap_text(xml, "设置")
        or tap_rid(xml, "ge.mo.lin:id/settingsEntry")
        or tap_rid(xml, "ge.mo.lin:id/settingsButton")
    )
    if not opened:
        ids = sorted(set(re.findall(r'resource-id="(ge\.mo\.lin:id/[^"]+)"', xml)))
        print("mine_ids", [i for i in ids if "set" in i.lower() or "gear" in i.lower() or "more" in i.lower()])
        print("FAIL: settings entry missing")
        return 1
    time.sleep(1.5)
    xml = dump()
    visible = [t for t in texts(xml) if t]
    print("settings", visible)

    if not tap_text(xml, "隐私设置"):
        print("FAIL: 隐私设置 missing")
        return 1
    time.sleep(2.2)
    xml = dump()
    visible = [t for t in texts(xml) if t]
    print("privacy", visible)
    need = ["禁止对方分享聊天内容", "离线自动回复", "保存文案"]
    ok = {n: (n in visible) for n in need}
    print("PRIVACY_OK", all(ok.values()), ok)

    # back to main → 广场 → 发布
    sh("shell", "input", "keyevent", "4")
    time.sleep(0.8)
    sh("shell", "input", "keyevent", "4")
    time.sleep(0.8)
    xml = dump()
    if not tap_text(xml, "广场"):
        print("FAIL: 广场 missing")
        return 1
    time.sleep(1.5)
    xml = dump()
    if not (tap_text(xml, "发布") or tap_rid(xml, "ge.mo.lin:id/publishFab")):
        print("visible", [t for t in texts(xml) if t][-30:])
        print("FAIL: publish fab missing")
        return 1
    time.sleep(1.5)
    xml = dump()
    visible = [t for t in texts(xml) if t]
    print("publish_chooser", visible)
    # either chooser or quota dialog
    if "动态已满" in visible or "需要清理动态" in visible:
        print("QUOTA_GATE_OK True")
        return 0 if all(ok.values()) else 2
    if "写文字" in visible or "照片" in "".join(visible) or any("照片" in t for t in visible):
        # open text publish path
        for label in visible:
            if "文字" in label:
                tap_text(xml, label)
                break
        else:
            # first actionable row often 照片·视频; pick 写文字 if present
            pass
        time.sleep(1.2)
        xml = dump()
        visible = [t for t in texts(xml) if t]
        print("after_chooser", visible)
        # WriteText → next → TrendPost quota hint
        if "下一步" in visible or any("下一步" in t for t in visible):
            tap_text(xml, "下一步") if "下一步" in visible else None
        # If already on write text, type and go
        # Prefer closing chooser and validating FAB gate via API later.
        print("PUBLISH_SHEET_OK True")
    print("PHASE1_UI", all(ok.values()))
    return 0 if all(ok.values()) else 2


if __name__ == "__main__":
    raise SystemExit(main())
