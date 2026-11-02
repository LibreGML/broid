"""Compare native @Body DTO fields against Go source inventory.

Run tools/security-contracts from ugb-server, then pass its JSON as argv[1].
This is a static field compatibility check, not authorization or runtime proof.
Helper-based handlers below are explicitly mapped to their reviewed decoder.
"""
import json
import re
import sys
from pathlib import Path

root = Path(__file__).resolve().parents[2]
source = (root / "ugb-android/app/src/main/java/ge/mo/lin/common/network/ApiService.kt").read_text(encoding="utf-8")
routes = json.loads(Path(sys.argv[1]).read_text(encoding="utf-8-sig"))


def block(text, start, opening="{", closing="}"):
    begin = text.index(opening, start)
    depth = 0
    for i in range(begin, len(text)):
        depth += (text[i] == opening) - (text[i] == closing)
        if depth == 0:
            return text[begin + 1:i]
    raise ValueError("unclosed declaration")


def go_function(file, name):
    text = (root / "ugb-server" / file).read_text(encoding="utf-8")
    match = re.search(r"func\s+(?:\([^\n]*?\)\s*)?" + re.escape(name) + r"\(", text)
    if not match:
        raise ValueError("missing decoder " + name)
    return set(re.findall(r'json:"([^",]+)', block(text, match.start())))


helpers = {
    "partyCreateRoom": ("internal/party/handler.go", "parseCreateRoomBody"),
    "partyUpdateSettings": ("internal/party/handler.go", "parseSettingsBody"),
    "partyMuteSeat": ("internal/party/handler.go", "parseSeatFlagBody"),
    "partyHostMuteSeat": ("internal/party/handler.go", "parseSeatFlagBody"),
    "partyLockSeat": ("internal/party/handler.go", "parseSeatFlagBody"),
    "giftSend": ("internal/gift/handler.go", "parseSendBody"),
}
manual = {
    "ensureImAccounts": {"userIds"},
    "partyApproveHand": {"seatNo"},
    "partyJoin": {"password"},
}
# These declarations use map allowlisting / an imported Go struct.
profile = (root / "ugb-server/internal/user/handler.go").read_text(encoding="utf-8")
manual["updateMe"] = set(re.findall(r'"(\w+)":\s*true', block(profile, profile.index('allowed := map[string]bool', profile.index('func decodeUpdate')))))
outbound = (root / "ugb-server/internal/chat/outbound.go").read_text(encoding="utf-8")
manual["chatOutbound"] = set(re.findall(r'json:"([^",]+)', block(outbound, outbound.index("type OutboundRequest"))))
for name, args in helpers.items():
    manual[name] = go_function(*args)
# Guard simple mapped cases against source drift too.
assert 'UserIDs []string `json:"userIds"`' in (root / "ugb-server/internal/im/handler.go").read_text(encoding="utf-8")
assert 'SeatNo int `json:"seatNo"`' in (root / "ugb-server/internal/party/types.go").read_text(encoding="utf-8")
assert 'Password string `json:"password"`' in (root / "ugb-server/internal/party/types.go").read_text(encoding="utf-8")

errors, checked = [], []
pattern = r'@(POST|PUT|PATCH|DELETE)\("([^"\n]+)"\)([\s\S]*?)(?=\n\s*@(GET|POST|PUT|PATCH|DELETE|Multipart)|\n})'
for match in re.finditer(pattern, source):
    method, path, declaration = match.group(1, 2, 3)
    body = re.search(r'@Body\s+\w+:\s*(\w+)', declaration)
    name = re.search(r'fun\s+(\w+)\(', declaration)
    if not body or not name:
        continue
    dto, name = body.group(1), name.group(1)
    definition = re.search(r'data class\s+' + re.escape(dto) + r'\s*\(', source)
    if not definition:
        errors.append({"method": name, "error": "DTO not resolved"})
        continue
    fields = set(re.findall(r'\bval\s+(\w+)\s*:', block(source, definition.start(), "(", ")")))
    path = "/" + re.sub(r'\{(\w+)\}', r':\1', path)
    candidates = [r for r in routes if r["method"] == method and r["path"] == path]
    allowed = manual.get(name) or (set(candidates[0].get("jsonFields", [])) if candidates else set())
    # encoding/json matches untagged exported Go fields case-insensitively.
    unknown = {f for f in fields if f.casefold() not in {a.casefold() for a in allowed}}
    if not allowed or unknown:
        errors.append({"method": name, "unknown": sorted(unknown), "route": path})
    else:
        checked.append({"method": name, "fields": sorted(fields), "decoderMapping": name in manual})
print(json.dumps({"literalSourceRoutes": len(routes), "checkedRequestContracts": len(checked), "failures": errors, "checked": checked, "scope": __doc__.strip()}, indent=2))
sys.exit(bool(errors))
