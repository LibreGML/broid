"""Dedupe identical density drawables + compress fat PNGs to WebP (keep alpha)."""
from __future__ import annotations

import hashlib
from pathlib import Path

from PIL import Image

RES = Path(r"C:\Users\17786\Test\ugb-android\app\src\main\res")
ASSETS = Path(r"C:\Users\17786\Test\ugb-android\app\src\main\assets")
DENSITY_RANK = {
    "drawable-xxxhdpi": 6,
    "drawable-xxhdpi": 5,
    "drawable-xhdpi": 4,
    "drawable-hdpi": 3,
    "drawable-mdpi": 2,
    "drawable": 1,
    "drawable-nodpi": 5,
    "drawable-anydpi": 5,
}


def main() -> None:
    dup_video = ASSETS / "login_bg_video.mp4"
    if dup_video.exists():
        print(f"DEL assets video {dup_video.stat().st_size}")
        dup_video.unlink()

    pag = ASSETS / "random_room_pop_bg_nor.pag"
    if pag.exists():
        print(f"DEL unused pag {pag.stat().st_size}")
        pag.unlink()

    by_name: dict[str, list[tuple[Path, str, int, str]]] = {}
    for d in RES.glob("drawable*"):
        if not d.is_dir():
            continue
        for f in d.iterdir():
            if f.suffix.lower() not in {".png", ".jpg", ".jpeg", ".webp"}:
                continue
            if f.name.endswith(".9.png"):
                continue
            h = hashlib.sha256(f.read_bytes()).hexdigest()
            by_name.setdefault(f.name, []).append(
                (f, h, DENSITY_RANK.get(d.name, 0), d.name)
            )

    removed_bytes = 0
    removed_files = 0
    for name, entries in by_name.items():
        hashes: dict[str, list[tuple[Path, int, str]]] = {}
        for path, h, rank, dirname in entries:
            hashes.setdefault(h, []).append((path, rank, dirname))
        for h, group in hashes.items():
            if len(group) < 2:
                continue
            group.sort(key=lambda x: x[1], reverse=True)
            keep = group[0]
            for path, rank, dirname in group[1:]:
                sz = path.stat().st_size
                path.unlink()
                removed_bytes += sz
                removed_files += 1
                print(f"DEDUP keep={keep[2]}/{name} del={dirname}/{name} -{sz}")

    print(f"DEDUP_DONE files={removed_files} bytes={removed_bytes}")

    min_bytes = 180_000
    converted = 0
    saved = 0
    candidates: list[Path] = []
    for d in RES.glob("drawable*"):
        if not d.is_dir():
            continue
        for f in d.glob("*.png"):
            if f.name.endswith(".9.png"):
                continue
            if f.stat().st_size >= min_bytes:
                candidates.append(f)
    for f in ASSETS.rglob("*.png"):
        if f.stat().st_size >= min_bytes:
            candidates.append(f)

    for src in candidates:
        try:
            im = Image.open(src)
            im.load()
            has_alpha = im.mode in ("RGBA", "LA") or (
                im.mode == "P" and "transparency" in im.info
            )
            im = im.convert("RGBA" if has_alpha else "RGB")
            dest = src.with_suffix(".webp")
            tmp = dest if not dest.exists() else src.with_suffix(".tmp.webp")
            im.save(tmp, format="WEBP", quality=80, method=6)
            new_sz = tmp.stat().st_size
            old_sz = src.stat().st_size
            if new_sz + 2048 < old_sz:
                if dest != tmp:
                    if dest.exists():
                        dest.unlink()
                    tmp.rename(dest)
                src.unlink()
                converted += 1
                saved += old_sz - new_sz
                rel = str(src).split("main" + chr(92))[-1]
                print(f"WEBP {rel} {old_sz}->{new_sz}")
            else:
                tmp.unlink(missing_ok=True)
                print(f"SKIP {src.name} webp not smaller ({old_sz}->{new_sz})")
        except Exception as e:  # noqa: BLE001
            print(f"FAIL {src}: {e}")

    print(f"WEBP_DONE converted={converted} saved={saved}")


if __name__ == "__main__":
    main()
