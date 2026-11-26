#!/usr/bin/env bash
# Cobertura combinada (unitario + integracao), excluindo sqlc gen.
# Falha se statements < 80%.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

UNIT_OUT="${COVERAGE_UNIT_OUT:-/tmp/financaspro-unit.out}"
INT_OUT="${COVERAGE_INT_OUT:-/tmp/financaspro-int.out}"
MERGED_OUT="${COVERAGE_OUT:-/tmp/financaspro-merged.out}"
THRESHOLD="${COVERAGE_THRESHOLD:-80}"

COVERPKG="$(go list ./server/... | grep -v '/database/gen$' | paste -sd, -)"

echo "[*] unitarios..."
go test $(go list ./server/... | grep -v '/database/gen') \
  -coverpkg="$COVERPKG" \
  -coverprofile="$UNIT_OUT" \
  -covermode=atomic \
  -count=1

echo "[*] integracao..."
./scripts/database/test-db.sh \
  -coverpkg="$COVERPKG" \
  -coverprofile="$INT_OUT" \
  -covermode=atomic

echo "[*] merge..."
python3 - "$UNIT_OUT" "$INT_OUT" "$MERGED_OUT" "$ROOT" <<'PY'
import sys
from collections import defaultdict

unit_out, int_out, merged_out, root = sys.argv[1:5]

def normalize(loc: str) -> str:
    if "financaspro/server/" in loc:
        return "financaspro/server/" + loc.split("financaspro/server/", 1)[1]
    if "/server/" in loc:
        return "financaspro/server/" + loc.split("/server/", 1)[1]
    return loc

def load(path: str):
    blocks = {}
    with open(path) as f:
        next(f)  # mode
        for line in f:
            line = line.strip()
            if not line:
                continue
            loc, stmts, count = line.rsplit(" ", 2)
            loc = normalize(loc)
            stmts, count = int(stmts), int(count)
            if loc in blocks:
                s0, c0 = blocks[loc]
                blocks[loc] = (max(s0, stmts), max(c0, count))
            else:
                blocks[loc] = (stmts, count)
    return blocks

b1, b2 = load(unit_out), load(int_out)
merged = {}
for loc in set(b1) | set(b2):
    s1, c1 = b1.get(loc, (0, 0))
    s2, c2 = b2.get(loc, (0, 0))
    stmts = s1 or s2
    if s1 and s2:
        stmts = max(s1, s2)
    merged[loc] = (stmts, max(c1, c2))

with open(merged_out, "w") as f:
    f.write("mode: atomic\n")
    for loc, (stmts, count) in sorted(merged.items()):
        # go tool cover precisa de path no filesystem
        abs_loc = loc
        if loc.startswith("financaspro/server/"):
            abs_loc = f"{root}/server/" + loc[len("financaspro/server/") :]
        f.write(f"{abs_loc} {stmts} {count}\n")

cov = sum(s for s, c in merged.values() if c > 0)
tot = sum(s for s, _ in merged.values())
pct = 100.0 * cov / tot if tot else 0.0
print(f"coverage: {cov}/{tot} statements ({pct:.1f}%)")
open(merged_out + ".pct", "w").write(f"{pct:.1f}\n")
PY

PCT="$(cat "${MERGED_OUT}.pct")"
go tool cover -func="$MERGED_OUT" | tail -1
echo "[+] cobertura combinada: ${PCT}% (limite ${THRESHOLD}%)"

python3 - "$PCT" "$THRESHOLD" <<'PY'
import sys
pct, thr = float(sys.argv[1]), float(sys.argv[2])
if pct + 1e-9 < thr:
    raise SystemExit(f"FAIL: cobertura {pct:.1f}% < {thr:.0f}%")
print(f"OK: {pct:.1f}% >= {thr:.0f}%")
PY
