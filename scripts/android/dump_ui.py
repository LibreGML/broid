#!/usr/bin/env python3
import re, subprocess, sys, time
from pathlib import Path
serial = sys.argv[1] if len(sys.argv) > 1 else "192.168.0.178:5555"
out = Path(sys.argv[2]) if len(sys.argv) > 2 else Path(r"C:\Users\17786\Test\ui_nav.xml")
for attempt in range(4):
    # Device uiautomator often SIGSEGV after writing a valid dump; ignore exit code.
    subprocess.call(["adb", "-s", serial, "shell", "uiautomator", "dump", "--compressed", "/sdcard/ui.xml"])
    rc = subprocess.call(["adb", "-s", serial, "pull", "/sdcard/ui.xml", str(out)])
    if rc == 0 and out.exists() and out.stat().st_size > 100:
        xml = out.read_text(encoding="utf-8")
        if "<hierarchy" in xml:
            texts = [t for t in re.findall(r'text="([^"]*)"', xml) if t]
            print("OK", len(xml), "texts", len(texts))
            print("TEXTS", texts[-40:])
            sys.exit(0)
    print("dump_fail", attempt)
    time.sleep(2)
print("FAIL")
sys.exit(1)
