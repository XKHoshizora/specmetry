"""Offline check of the B-159-1 conditions on run 46941725474's raw output.

Usage: python -I mapped_edges.py <repo root>

Reads the three archived artifact ZIPs of run 46941725474 (read only; each
ZIP's SHA-256 is first checked against the run directory's SHA256SUMS), and
from each job's raw.jsonl the first call's GOROOT and the third call's
package list of both configurations (each stdout's SHA-256 is checked against
its record). For every ImportMap entry of every listed package, it checks
the six conditions of tool record §14.2 rule 2 and prints the counts and
every entry that fails one.

It does not run B5 or the conditional checks: it says nothing about which
files compile under the production variants, and it is not a formal run.
"""
import base64
import hashlib
import json
import ntpath
import pathlib
import posixpath
import sys
import zipfile

sys.stdout.reconfigure(newline="\n")  # LF on every platform
root = pathlib.Path(sys.argv[1])
run = root / "docs" / "evidence" / "wp2.5-c9-run-1" / "run-46941725474"
sums = {}
for line in (run / "SHA256SUMS").read_text(encoding="utf-8").splitlines():
    h, name = line.split(" *./", 1)
    sums[name] = h


def stream(b):
    """The JSON objects of a go list -json stream."""
    dec = json.JSONDecoder()
    s = b.decode("utf-8")
    i, out = 0, []
    while True:
        while i < len(s) and s[i] in " \t\r\n":
            i += 1
        if i >= len(s):
            return out
        o, i = dec.raw_decode(s, i)
        out.append(o)


def stdout(rec):
    v = rec["value"]
    b = base64.b64decode(v["stdout"]) if v["stdout"] else b""
    assert hashlib.sha256(b).hexdigest() == v["stdout_sha256"], rec["name"]
    return b


total_fail = 0
for runner in ("ubuntu-latest", "macos-latest", "windows-latest"):
    name = f"c9evidence-records-{runner}.zip"
    zb = (run / name).read_bytes()
    assert hashlib.sha256(zb).hexdigest() == sums[name], name
    with zipfile.ZipFile(run / name) as z:
        member = [n for n in z.namelist() if n.endswith("raw.jsonl")]
        assert len(member) == 1, member
        recs = {}
        for line in z.read(member[0]).decode("utf-8").splitlines():
            o = json.loads(line)
            if "name" in o:
                recs[o["name"]] = o
    configs = sorted({n.rsplit("/", 1)[0] for n in recs if n.endswith("/call3-list")})
    for cfg in configs:
        env = json.loads(stdout(recs[cfg + "/call1-env"]))
        goroot = env["GOROOT"]
        pathmod = ntpath if cfg.startswith("windows/") else posixpath
        pkgs = stream(stdout(recs[cfg + "/call3-list"]))
        count = {}
        for p in pkgs:
            count[p["ImportPath"]] = count.get(p["ImportPath"], 0) + 1
        table = {p["ImportPath"]: p for p in pkgs}
        edges = fails = 0
        families = {}
        for p in pkgs:
            for raw, to in sorted((p.get("ImportMap") or {}).items()):
                edges += 1
                fam = "/".join(raw.split("/")[:3])
                families[fam] = families.get(fam, 0) + 1
                why = []
                if not p.get("Standard"):
                    why.append("non-standard importer")
                if to != "vendor/" + raw:
                    why.append("not vendor/ plus the source path")
                if to not in (p.get("Imports") or []):
                    why.append("not in Imports")
                if count.get(to, 0) != 1:
                    why.append(f"listed {count.get(to, 0)} times")
                else:
                    t = table[to]
                    if not t.get("Standard") or "Module" in t:
                        why.append("not a standard library package")
                    want = pathmod.join(goroot, "src", *to.split("/"))
                    if pathmod.normpath(t.get("Dir", "")) != pathmod.normpath(want):
                        why.append(f"Dir {t.get('Dir')!r}, want {want!r}")
                if why:
                    fails += 1
                    print(f"  FAIL {cfg} {p['ImportPath']}: {raw} -> {to}: {'; '.join(why)}")
        total_fail += fails
        fam = ", ".join(f"{k} {v}" for k, v in sorted(families.items()))
        print(f"{runner} {cfg}: GOROOT {goroot}; {len(pkgs)} packages; {edges} ImportMap entries ({fam}); {fails} fail")
print(f"total failing entries: {total_fail}")
