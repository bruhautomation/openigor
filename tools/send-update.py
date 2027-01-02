#!/usr/bin/env python3
"""Sends a device a new version over the network, from this computer:

    python tools/send-update.py <address> <file.igor>

The file is what tools/build made for this device (the whole system, signed with your key), or what
tools/programs made (the program alone). The device shows its code under Settings, About; it is asked for
once and what it gives back is kept beside your other settings. Igor Hub does the same
with a click.
"""
import getpass, hashlib, http.client, json, pathlib, sys, time

if len(sys.argv) != 3:
    sys.exit(__doc__)
host, file = sys.argv[1], pathlib.Path(sys.argv[2])
kept = pathlib.Path.home() / ".config" / "igor" / "devices.json"
keys = json.loads(kept.read_text()) if kept.exists() else {}


def ask(method, path, body=None, **head):
    c = http.client.HTTPConnection(host, timeout=900)
    c.request(method, path, body, {"X-Igor": "1", "Cookie": "igor=" + keys.get(host, ""), **head})
    r = c.getresponse()
    return r.status, r.read().decode("utf-8", "replace").strip(), r.getheader("Set-Cookie") or ""


def state():
    return json.loads(ask("GET", "/api/state")[1])


if ask("GET", "/api/state")[0] == 401:
    code = getpass.getpass("The code on its screen, or in Home Assistant: ")
    status, said, cookie = ask("POST", "/api/enter", json.dumps({"code": code.strip()}))
    if status != 200:
        sys.exit(said)
    keys[host] = cookie.split("igor=", 1)[1].split(";", 1)[0]
    kept.parent.mkdir(parents=True, exist_ok=True)
    kept.write_text(json.dumps(keys))
    kept.chmod(0o600)

was = state()
if not was["update"]["can"]:
    sys.exit("It takes no updates over the network yet: put this version on it over USB once.")
b = file.read_bytes()
print(f'{was["name"]} runs {was["version"]}. Sending {file.name}, {len(b) / 1e6:.0f} MB …')
status, said, _ = ask("POST", "/api/update", b, **{"Content-Type": "application/octet-stream", "X-Igor-Sum": hashlib.sha256(b).hexdigest()})
if status != 200:
    sys.exit(said)
last = ""
for _ in range(100):
    time.sleep(3)
    try:
        s = state()
    except (OSError, http.client.HTTPException, ValueError):
        continue  # it starts again
    said = s["update"].get("said", "")
    if said != last:
        print(s["version"], "·", said)
        last = said
    if said.startswith(("done", "failed")):
        sys.exit(said.startswith("failed"))
sys.exit("It has not said how it went.")
