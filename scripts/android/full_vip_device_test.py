#!/usr/bin/env python3
"""Comprehensive VIP feature device verification via adb UI + logcat."""
from __future__ import annotations

import re
import subprocess
import sys
import time
from dataclasses import dataclass, field
from pathlib import Path

S = sys.argv[1] if len(sys.argv) > 1 else "192.168.0.178:5555"
UI = Path(r"C:\Users\17786\Test\ui_full_test.xml")
REPORT: list[str] = []


@dataclass
class Case:
    name: str
    ok: bool
    detail: str = ""


results: list[Case] = []


def sh(*args: str, check: bool = False) -> int:
    rc = subprocess.call(["adb", "-s", S, *args])
    if check and rc != 0:
        raise RuntimeError(f"adb {' '.join(args)} -> {rc}")
    return rc


def out(*args: str) -> str:
    return subprocess.check_output(["adb", "-s", S, *args], stderr=subprocess.STDOUT).decode(
        "utf-8", "ignore"
    )


def dump() -> str:
    for _ in range(5):
        sh("shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml")
        sh("pull", "/sdcard/ui.xml", str(UI))
        if UI.exists() and UI.stat().st_size > 100:
            xml = UI.read_text(encoding="utf-8")
            if "<hierarchy" in xml:
                return xml
        time.sleep(1)
    raise RuntimeError("uiautomator dump failed")


def texts(xml: str) -> list[str]:
    return [t for t in re.findall(r'text="([^"]*)"', xml) if t]


def tap_text(xml: str, text: str) -> bool:
    m = re.search(rf'text="{re.escape(text)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    sh("shell", "input", "tap", str(x), str(y))
    print(f"  tap text={text!r} @{x},{y}")
    return True


def tap_rid(xml: str, rid: str) -> bool:
    m = re.search(rf'resource-id="{re.escape(rid)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
    if not m:
        return False
    x = (int(m.group(1)) + int(m.group(3))) // 2
    y = (int(m.group(2)) + int(m.group(4))) // 2
    sh("shell", "input", "tap", str(x), str(y))
    print(f"  tap rid={rid} @{x},{y}")
    return True


def switch_checked(xml: str, rid: str) -> bool | None:
    m = re.search(rf'resource-id="{re.escape(rid)}"[^>]*checked="(true|false)"', xml)
    return None if not m else m.group(1) == "true"


def cold_start() -> None:
    sh("shell", "am", "force-stop", "ge.mo.lin")
    sh("shell", "monkey", "-p", "ge.mo.lin", "-c", "android.intent.category.LAUNCHER", "1")
    time.sleep(3.5)


def open_privacy(xml: str | None = None) -> str:
    xml = xml or dump()
    assert tap_text(xml, "我的"), "no 我的"
    time.sleep(1.5)
    xml = dump()
    assert tap_rid(xml, "ge.mo.lin:id/settingsEntry") or tap_text(xml, "设置"), "no settings"
    time.sleep(1.2)
    xml = dump()
    assert tap_text(xml, "隐私设置"), "no privacy"
    time.sleep(2.2)
    return dump()


def open_publish_sheet() -> str:
    xml = dump()
    assert tap_text(xml, "广场"), "no 广场"
    time.sleep(1.5)
    xml = dump()
    for _ in range(5):
        tap_rid(xml, "ge.mo.lin:id/publishFab") or tap_text(xml, "发布")
        time.sleep(2.0)
        xml = dump()
        ts = texts(xml)
        if any(x in ts for x in ("写文字", "照片/视频", "取消", "动态已满", "需要清理动态")):
            return xml
        print("  retry publish sheet", ts[-10:])
    raise AssertionError("publish sheet not opened")


def record(name: str, ok: bool, detail: str = "") -> None:
    results.append(Case(name, ok, detail))
    mark = "PASS" if ok else "FAIL"
    print(f"[{mark}] {name}" + (f" — {detail}" if detail else ""))


def test_privacy_ui_and_toggles() -> None:
    print("\n=== A. Privacy settings UI + toggles ===")
    cold_start()
    xml = open_privacy()
    ts = texts(xml)
    need = ["禁止对方分享聊天内容", "离线自动回复", "保存文案", "在线隐身", "隐藏人气等级"]
    missing = [n for n in need if n not in ts]
    record("privacy_ui_strings", not missing, f"missing={missing}")

    # Ensure block share ON for later chat test (VIP account)
    before = switch_checked(xml, "ge.mo.lin:id/switchBlockShare")
    if before is False:
        tap_rid(xml, "ge.mo.lin:id/switchBlockShare")
        time.sleep(2.0)
        xml = dump()
    after = switch_checked(xml, "ge.mo.lin:id/switchBlockShare")
    record("block_share_switch_on", after is True, f"before={before} after={after}")

    # Auto-reply: set text + enable + save
    tap_rid(xml, "ge.mo.lin:id/autoReplyInput")
    time.sleep(0.3)
    # clear then type
    for _ in range(30):
        sh("shell", "input", "keyevent", "67")  # DEL
    sh("shell", "input", "text", "device_test_autoreply")
    time.sleep(0.5)
    if switch_checked(dump(), "ge.mo.lin:id/switchAutoReply") is not True:
        tap_rid(dump(), "ge.mo.lin:id/switchAutoReply")
        time.sleep(1.5)
    tap_text(dump(), "保存文案")
    time.sleep(1.8)
    xml = dump()
    auto_on = switch_checked(xml, "ge.mo.lin:id/switchAutoReply") is True
    has_text = "device_test_autoreply" in texts(xml) or 'text="device_test_autoreply"' in xml
    record("auto_reply_enable_save", auto_on and has_text, f"on={auto_on} text={has_text}")

    # Reload privacy page — persistence
    sh("shell", "input", "keyevent", "4")
    time.sleep(0.8)
    xml = dump()
    tap_text(xml, "隐私设置")
    time.sleep(2.0)
    xml = dump()
    persist_block = switch_checked(xml, "ge.mo.lin:id/switchBlockShare") is True
    persist_auto = switch_checked(xml, "ge.mo.lin:id/switchAutoReply") is True
    record("privacy_persist_reload", persist_block and persist_auto, f"block={persist_block} auto={persist_auto}")


def test_quota_hint() -> None:
    print("\n=== B. Trend quota hint + publish gate ===")
    cold_start()
    xml = open_publish_sheet()
    ts = texts(xml)
    if "动态已满" in ts or "需要清理动态" in ts:
        record("quota_gate_dialog", True, "blocked with dialog")
        return
    assert tap_text(xml, "写文字"), ts
    time.sleep(1.5)
    xml = dump()
    tap_rid(xml, "ge.mo.lin:id/contentInput") or tap_text(xml, "写下你想说的…")
    time.sleep(0.3)
    sh("shell", "input", "text", "vip_quota_ux_check")
    time.sleep(0.8)
    xml = dump()
    assert tap_text(xml, "下一步") or tap_rid(xml, "ge.mo.lin:id/nextButton"), texts(xml)
    time.sleep(2.5)
    xml = dump()
    ts = texts(xml)
    hint_ok = any(("还可发" in t) or ("会员无限" in t) or ("需要清理" in t) for t in ts)
    rid_ok = 'resource-id="ge.mo.lin:id/quotaHint"' in xml
    record("quota_hint_on_post", hint_ok and rid_ok, f"texts={[t for t in ts if '会员' in t or '还可' in t or '清理' in t]}")
    # VIP account should show unlimited
    vip_hint = any("会员无限" in t for t in ts)
    record("vip_unlimited_label", vip_hint, f"hint={ [t for t in ts if '会员' in t or '还可' in t] }")
    # publish button present and not crash
    record("post_page_stable", "发布" in ts and "发布动态" in ts, f"keys={ts[:8]}")


def test_block_share_chat() -> None:
    print("\n=== C. Block-share FLAG_SECURE + forward gate ===")
    cold_start()
    sh("logcat", "-c")
    xml = dump()
    tap_text(xml, "消息")
    time.sleep(1.8)
    peers = ["波哥", "大叔的外表小鲜肉的心"]
    found = False
    for _ in range(10):
        xml = dump()
        for p in peers:
            if tap_text(xml, p):
                found = True
                print(f"  opened peer={p}")
                break
        if found:
            break
        sh("shell", "input", "swipe", "360", "900", "360", "400", "300")
        time.sleep(0.7)
    record("open_vip_peer_chat", found, "need VIP peer with block_share")
    if not found:
        return
    time.sleep(3.5)
    logs = out("logcat", "-d", "-t", "300")
    blocked_log = "blocked=true" in logs and "UgbBlockShare" in logs
    record("block_share_log", blocked_log, "UgbBlockShare peer blocked=true")

    wg = out("shell", "dumpsys", "window", "windows")
    secure_flag = False
    for block in wg.split("Window{"):
        if "ChatActivity" in block and "SECURE" in block:
            secure_flag = True
            break
    record("flag_secure_window", secure_flag, "ChatActivity fl contains SECURE")

    # screencap should be black when SECURE
    sh("shell", "screencap", "-p", "/sdcard/vip_secure.png")
    sh("pull", "/sdcard/vip_secure.png", r"C:\Users\17786\Test\vip_secure.png")
    black = False
    try:
        from PIL import Image
        import statistics

        im = Image.open(r"C:\Users\17786\Test\vip_secure.png").convert("RGB")
        w, h = im.size
        vals = []
        for i in range(16):
            for j in range(10):
                vals.append(sum(im.getpixel((int((i + 0.5) * w / 16), int((j + 0.5) * h / 10)))) / 3)
        mean = statistics.mean(vals)
        black = mean < 5
        record("screencap_blocked", black, f"mean_luma={mean:.2f}")
    except Exception as e:
        size = Path(r"C:\Users\17786\Test\vip_secure.png").stat().st_size
        black = size < 10000
        record("screencap_blocked", black, f"pil_fail={e} size={size}")

    # Long-press a message bubble to open action menu; 转发 should be absent
    xml = dump()
    # find a message text node and long-press
    bubble = None
    for t in texts(xml):
        if t in ("请输入消息...", "发送", "波哥", "离线", "在线") or len(t) < 1:
            continue
        if re.fullmatch(r"\d{1,2}:\d{2}|\d{1,2}-\d{1,2}.*|昨天.*|刚刚", t):
            continue
        m = re.search(rf'text="{re.escape(t)}"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', xml)
        if not m:
            continue
        y1, y2 = int(m.group(2)), int(m.group(4))
        if 180 < y1 < 1000 and (y2 - y1) < 400:
            bubble = (t, (int(m.group(1)) + int(m.group(3))) // 2, (y1 + y2) // 2)
            break
    if bubble:
        t, x, y = bubble
        print(f"  longpress bubble={t!r} @{x},{y}")
        sh("shell", "input", "swipe", str(x), str(y), str(x), str(y), "900")
        time.sleep(1.2)
        xml = dump()
        ts = texts(xml)
        has_forward = any(t == "转发" or "转发" in t for t in ts)
        has_menu = any(t in ("复制", "删除", "多选", "引用", "表情") or "复制" in t for t in ts)
        record(
            "forward_hidden_in_menu",
            (not has_forward) and has_menu,
            f"forward={has_forward} menu={has_menu} items={[t for t in ts if len(t) < 8][:20]}",
        )
        sh("shell", "input", "keyevent", "4")  # dismiss
    else:
        record("forward_hidden_in_menu", False, "no bubble to long-press")


def test_non_vip_peer_no_secure() -> None:
    print("\n=== D. Non-protected peer should NOT lock screen ===")
    cold_start()
    sh("logcat", "-c")
    xml = dump()
    tap_text(xml, "消息")
    time.sleep(1.5)
    xml = dump()
    # 王莹轩 previously had no VIP block
    if not tap_text(xml, "王莹轩"):
        # tap first private chat that isn't VIP peers
        record("open_normal_peer", False, "王莹轩 not in list")
        return
    time.sleep(3)
    logs = out("logcat", "-d", "-t", "200")
    # blocked=false expected
    ok = ("blocked=false" in logs) or ("UgbBlockShare" in logs and "blocked=true" not in logs.split("UgbBlockShare")[-1][:80])
    # stronger: parse last UgbBlockShare line
    last = [ln for ln in logs.splitlines() if "UgbBlockShare" in ln and "peer=" in ln]
    if last:
        ok = "blocked=false" in last[-1]
        detail = last[-1]
    else:
        detail = "no log"
        ok = False
    record("normal_peer_no_block", ok, detail[-120:])

    wg = out("shell", "dumpsys", "window", "windows")
    secure = False
    for block in wg.split("Window{"):
        if "ChatActivity" in block and re.search(r"\bSECURE\b", block):
            secure = True
            break
    record("normal_peer_no_secure_flag", not secure, f"secure={secure}")


def test_no_crash() -> None:
    print("\n=== E. Crash / ANR scan ===")
    logs = out("logcat", "-d", "-t", "2000")
    fatal = [ln for ln in logs.splitlines() if "FATAL EXCEPTION" in ln and "ge.mo.lin" in ln]
    anr = [ln for ln in logs.splitlines() if "ANR in ge.mo.lin" in ln]
    record("no_fatal_exception", len(fatal) == 0, f"fatals={len(fatal)}")
    record("no_anr", len(anr) == 0, f"anrs={len(anr)}")


def main() -> int:
    print(f"Device {S}")
    test_privacy_ui_and_toggles()
    test_quota_hint()
    test_block_share_chat()
    test_non_vip_peer_no_secure()
    test_no_crash()

    print("\n======== SUMMARY ========")
    failed = [c for c in results if not c.ok]
    for c in results:
        print(f"{'PASS' if c.ok else 'FAIL'}\t{c.name}\t{c.detail}")
    print(f"total={len(results)} pass={len(results)-len(failed)} fail={len(failed)}")
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())
