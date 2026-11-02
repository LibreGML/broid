"""Check that optimized Retrofit response models survive reflection-only use.

Run after :app:assembleReleaseValidation. No device, credentials or dependencies.
"""
from pathlib import Path
import argparse
import json
import re
import sys

ROOT = Path(__file__).resolve().parent.parent.parent
NETWORK = ROOT / "ugb-android/app/src/main/java/ge/mo/lin/common/network"

def return_types(source):
    for match in re.finditer(r"suspend fun (\w+)\(", source):
        index, depth, quoted, escaped = match.end(), 1, False, False
        while index < len(source) and depth:
            char = source[index]
            if escaped:
                escaped = False
            elif char == "\\":
                escaped = True
            elif char == '"':
                quoted = not quoted
            elif not quoted:
                if char == "(": depth += 1
                elif char == ")": depth -= 1
            index += 1
        end = source.find("\n", index)
        line = source[index:end if end >= 0 else len(source)].strip()
        if line.startswith(":"):
            yield match[1], set(re.findall(r"\b\w+\b", line[1:]))

def audit(mapping):
    models = set()
    for path in NETWORK.glob("*.kt"):
        models.update(re.findall(r"@Serializable\s+(?:(?:data|sealed|enum)\s+)?class\s+(\w+)", path.read_text(encoding="utf-8-sig")))
    retained = set(re.findall(r"^ge\.mo\.lin\.common\.network\.(\w+) ->", mapping.read_text(encoding="utf-8-sig"), re.M))
    required, missing, methods = set(), [], 0
    for method, types in return_types((NETWORK / "ApiService.kt").read_text(encoding="utf-8-sig")):
        response_models = types & models
        required.update(response_models)
        methods += 1
        lost = response_models - retained
        if lost:
            missing.append({"method": method, "missingModels": sorted(lost)})
    if not methods or not required or not retained:
        raise ValueError("No API/model/mapping data found; refusing an empty pass")
    return {"methodsWithExplicitReturnType": methods, "responseModels": len(required), "missing": missing}

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mapping", type=Path, default=ROOT / "ugb-android/app/build/outputs/mapping/releaseValidation/mapping.txt")
    parser.add_argument("--report", type=Path)
    args = parser.parse_args()
    try:
        report = audit(args.mapping)
    except (OSError, ValueError) as error:
        print(str(error), file=sys.stderr)
        return 2
    encoded = json.dumps(report, indent=2)
    if args.report:
        args.report.write_text(encoded + "\n", encoding="utf-8")
    print(encoded)
    return 1 if report["missing"] else 0

if __name__ == "__main__":
    raise SystemExit(main())
