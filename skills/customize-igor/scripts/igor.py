#!/usr/bin/env python3
"""Puts faces, themes and sounds on an Igor device, looks at them, and keeps the gallery in order. Nothing but Python is needed.

On a device (its address is in Home Assistant, on the device's page):
  igor.py login <address> [--code 123456]   signs in. The code is on the screen under Settings > About, and in Home Assistant as "Settings code"
  igor.py list                              what was added to it, and what it shows now
  igor.py picture <folder> [-o file.png]    how it would look there, without changing anything
          [--show home|saver|night|weather|calendar] [--at 10:08] [--size 1280x800] [--page 1]
  igor.py put <folder>                      brings it there, and does not use it yet
  igor.py use <folder> [--home] [--saver]   brings it there and uses it
  igor.py undo                              what was in use before comes back
  igor.py remove <folder or id>             takes it away again
  igor.py screen [-o file.png]              what the screen shows right now

In the gallery:
  igor.py new face|theme|sounds|panel <id> [--from <id>]   a folder to begin with, out of one that is there
  igor.py check [folder...]                 what is wrong; without a folder, all of the gallery
  igor.py index [--check]                   writes the pages of the gallery anew
  igor.py share <folder>                    shows all that would be public, and how to send it. It sends nothing

--device <address> chooses between several devices. Without it, it is the last one."""
import argparse
import base64
import hashlib
import json
import os
import re
import shutil
import struct
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
GALLERY = ROOT / 'gallery'
KEPT = Path(os.environ.get('IGOR_KEPT') or Path.home() / '.igor' / 'devices.json')  # a sign-in is a key: it stays out of the repository
KINDS = {'face': ('faces', 'face.json'), 'theme': ('themes', 'theme.json'), 'sounds': ('sounds', 'sounds.json'), 'panel': ('panels', 'panel.yaml')}
FORM = 'https://github.com/bruhautomation/igor/issues/new'
LICENSES = ['CC0-1.0', 'CC-BY-4.0', 'CC-BY-SA-4.0', 'MIT', 'Apache-2.0']
SHOTS = ['screenshot.png', 'screenshot.jpg', 'screenshot.webp']
# Files that may lie in a folder. A font needs its license beside it, and a word about it under "credits".
ALLOWED = {'.json', '.yaml', '.wav', '.ttf', '.otf', '.png', '.jpg', '.webp', '.md', '.txt'}
MOST, MOST_SHOT = 8 << 20, 1500 << 10
# The same kinds of things as in cmd/igorcheck/private.go.
PRIVATE = [('a hardware address', r'(?i)\b[0-9a-f]{2}([:-][0-9a-f]{2}){5}\b'), ('a network address', r'\b(?:10|11|192\.168|172\.(?:1[6-9]|2\d|3[01]))(?:\.\d{1,3}){2,3}\b'),
           ('an e-mail address', r'(?i)\b[a-z0-9._%+-]+@[a-z0-9-]+\.[a-z]{2,}\b'), ('a password or key', r'(?i)\b(ssid|psk|passphrase|password|secret|token|api[_-]?key)\b"?\s*[=:]\s*"?\S{3,}'),
           ("a person's folder", r'(?i)(?:/home/|/Users/|\\Users\\)[a-z][^\s/\\]+'), ("a home's own address", r'(?i)\b[\w-]+\.(?:local|lan|ui\.nabu\.casa|duckdns\.org)\b')]


class Stop(Exception):
    """Something the person can do something about."""


# The device

def kept():
    try:
        return json.loads(KEPT.read_text(encoding='utf-8'))
    except (OSError, ValueError):
        return {'last': '', 'devices': {}}


def keep(all_):
    KEPT.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    new = KEPT.with_name(KEPT.name + '.new')
    with os.fdopen(os.open(new, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600), 'w', encoding='utf-8') as f:
        json.dump(all_, f, indent=1)
    new.replace(KEPT)


class Device:
    def __init__(self, address=None):
        self.all = kept()
        self.at = plain(address) if address else self.all['last']
        self.is_ = self.all['devices'].get(self.at)
        if not self.is_:
            raise Stop('Sign in first: igor.py login <address>' if not self.at else f'Sign in to {self.at} first: igor.py login {self.at}')

    def ask(self, path, body=None):
        q = urllib.request.Request(f'http://{self.at}{path}', headers={'Cookie': 'igor=' + self.is_['cookie'], 'X-Igor': '1', 'Content-Type': 'application/json'},
                                   data=None if body is None else json.dumps(body).encode())
        try:
            with opener.open(q, timeout=60) as r:
                return r.read()
        except urllib.error.HTTPError as e:
            said = e.read().decode('utf-8', 'replace').strip()
            if e.code == 401:
                raise Stop(f'{self.at} wants the code again: igor.py login {self.at}') from None
            if e.code == 404 and path.startswith('/api/own'):
                raise Stop('The Igor on this device is too old for faces and themes of your own, or it has no screen. Update it in Igor Hub first.') from None
            raise Stop(f'The device said: {said or e.code}') from None
        except OSError as e:
            raise Stop(f'{self.at} does not answer ({getattr(e, "reason", e)}). Is it on, and is this computer in the same network?') from None

    def state(self):
        s = json.loads(self.ask('/api/state?all=1'))
        s['settings'] = {i['key']: i for g in s['groups'] for i in g['settings']}
        return s

    def set(self, want):
        """Changes settings, and keeps what they were."""
        have = self.state()['settings']
        gone = [k for k in want if k not in have]
        want = {k: v for k, v in want.items() if k in have}
        if gone:
            print('This device has no such setting, which is fine: ' + ', '.join(gone))
        before = {k: have[k]['value'] for k, v in want.items() if have[k]['value'] != v}
        wrong = json.loads(self.ask('/api/set', {'Set': want}) or b'{}') or {}
        for k, why in wrong.items():
            print(f'{k} was not changed: {why}')
            before.pop(k, None)
        if before:
            self.is_.setdefault('before', []).append(before)
            del self.is_['before'][:-20]
            keep(self.all)
        return not wrong


opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))  # a device is in the house, never behind a proxy


def plain(address):
    return re.sub(r'^https?://', '', address.strip()).strip('/')


def login(a):
    at = plain(a.address)
    code = a.code or input('The code of the device: ')
    q = urllib.request.Request(f'http://{at}/api/enter', headers={'X-Igor': '1'}, data=json.dumps({'Code': re.sub(r'\D', '', code)}).encode())
    try:
        with opener.open(q, timeout=15) as r:
            m = re.search(r'\bigor=([^;]+)', r.headers.get('Set-Cookie', ''))
    except urllib.error.HTTPError as e:
        raise Stop(e.read().decode('utf-8', 'replace').strip()) from None
    except OSError as e:
        raise Stop(f'{at} does not answer ({getattr(e, "reason", e)}).') from None
    if not m:
        raise Stop('That is no Igor.')
    all_ = kept()
    all_['devices'].setdefault(at, {})['cookie'] = m[1]
    all_['last'] = at
    keep(all_)
    s = Device(at).state()
    print(f'Signed in to {s["name"]} ({s["model"]}, Igor {s["version"]}). ' + ('Its screen is %d by %d.' % tuple(s['glass']) if s.get('glass') else 'It has no screen: sounds and lights only.'))


def list_(a):
    d = Device(a.device)
    s = d.state()
    print(f'{s["name"]} ({s["model"]}, Igor {s["version"]}) at {d.at}')
    for i, it in sorted((s.get('faces') or {}).items()):
        print(f'  {it["kind"]:6} {i:28} {it["name"]}' + (f' ({", ".join(it["use"])})' if it.get('use') else ''))
    for i, n in sorted((s.get('sounds') or {}).items(), key=lambda x: x[1]):
        print(f'  sound  {i:28} {n}')
    for k in ('home.style', 'saver.kind', 'look.theme', 'look.color', 'look.ground', 'sound.theme', 'lights.color'):
        if k in s['settings']:
            print(f'  {k} is {s["settings"][k]["value"]}')


# A folder

def folder(name):
    """A folder by its path, or by its id in the gallery."""
    p = Path(name)
    if not p.is_dir():
        found = [q for d, _ in KINDS.values() for q in [GALLERY / d / name] if q.is_dir()]
        if len(found) != 1:
            raise Stop(f'There is no folder {name}' if not found else f'There are several: {", ".join(shown(f) for f in found)}')
        p = found[0]
    return p.resolve()


def shown(p):
    try:
        return p.relative_to(ROOT).as_posix()
    except ValueError:
        return str(p)


def kind_of(p):
    for k, (_, f) in KINDS.items():
        if (p / f).is_file():
            return k
    raise Stop(f'{shown(p)} has no face.json, theme.json, sounds.json or panel.yaml')


def read(p):
    try:
        return json.loads(p.read_text(encoding='utf-8'))
    except ValueError as e:
        raise Stop(f'{shown(p)} is no JSON: {e}') from None


def pack(p, k):
    doc, files = read(p / KINDS[k][1]), {}
    if k == 'face':
        parts = doc.get('parts', []) + doc.get('tall', [])
        for n in sorted({*doc.get('fonts', {}).values(), doc.get('background', {}).get('image', ''), *(q.get('image', '') for q in parts)} - {''}):
            if n != Path(n).name or not (p / n).is_file():
                raise Stop(f'The file {n} has to lie beside face.json')
            files[n] = base64.b64encode((p / n).read_bytes()).decode()
    return {'kind': k, 'id': 'own-' + p.name, 'doc': doc, 'files': files}


def tunes(p):
    """The sounds of a set: for each what it is for, its id on a device, its name and the file."""
    s = read(p / 'sounds.json')
    for when, f in s['sounds'].items():
        b = (p / Path(f).name).read_bytes()
        yield when, 'own-' + hashlib.sha256(b).hexdigest()[:10], f'{s["name"]}: {Path(f).stem}'[:60], b


def put(a, use=False):
    p = folder(a.folder)
    k = kind_of(p)
    if k == 'panel':
        print(f'''A panel belongs to Igor Hub, and not to one device.
Open Igor > Panels, select a panel or make a new one, open "Edit as text", and put in all of
  {p / 'panel.yaml'}
with the names of things changed to your own. The app shows it before it is saved, and can undo it.''')
        return
    d = Device(a.device)
    want = {}
    if k == 'sounds':
        have = d.state().get('sounds')
        if have is None:
            raise Stop('This device makes no sounds of your own.')
        for when, i, name, b in tunes(p):
            if i not in have:
                d.ask('/api/sound', {'id': i, 'name': name, 'wav': base64.b64encode(b).decode()})
            want['sound.' + when] = i
        print(f'{len(want)} sounds are on the device.')
    else:
        q = pack(p, k)
        if k == 'theme':
            want = dict(q['doc'].get('settings', {}))
        if k == 'face' or q['doc'].get('colors'):
            d.ask('/api/own', q)
            print(f'{q["doc"]["name"]} is on the device, as {q["id"]}.')
            if k == 'theme':
                want['look.theme'] = q['id']
        if k == 'face':
            can = q['doc']['use']
            home, saver = a.home if use else False, a.saver if use else False
            if not home and not saver:
                home, saver = 'home' in can, 'screensaver' in can
            if home and 'home' not in can or saver and 'screensaver' not in can:
                raise Stop('It can be used for: ' + ', '.join(can))
            if home:
                want['home.style'] = q['id']
            if saver:
                want.update({'saver.kind': q['id'], 'saver.on': True})
    if use:
        if d.set(want):
            print('It is in use. igor.py undo brings back what was there before.')
    elif want:
        print('Not in use yet: igor.py use ' + a.folder)


def undo(a):
    d = Device(a.device)
    if not d.is_.get('before'):
        raise Stop('There is nothing to undo.')
    was = d.is_['before'].pop()
    wrong = json.loads(d.ask('/api/set', {'Set': was}) or b'{}') or {}
    keep(d.all)
    for k, v in was.items():
        print(f'{k} is {v} again' if k not in wrong else f'{k} could not be brought back: {wrong[k]}')


def remove(a):
    d = Device(a.device)
    s = d.state()
    if re.fullmatch(r'own-[0-9a-f]{10}', a.folder) and a.folder in (s.get('sounds') or {}):
        d.ask('/api/sound', {'id': a.folder})
    elif a.folder in (s.get('faces') or {}):
        d.ask('/api/own', {'id': a.folder})
    else:
        p = folder(a.folder)
        if kind_of(p) == 'sounds':
            for _, i, _, _ in tunes(p):
                d.ask('/api/sound', {'id': i})
        else:
            d.ask('/api/own', {'id': 'own-' + p.name})
    print('It is gone. Where it was in use, the device shows its own again.')


def picture(a):
    p = folder(a.folder)
    k, out = kind_of(p), Path(a.out) if a.out else p / 'screenshot.png'
    w, h = map(int, re.fullmatch(r'(\d+)x(\d+)', a.size or '1280x800').groups()) if re.fullmatch(r'(\d+x\d+)?', a.size or '') else sys.exit('The size is written like 1280x800')
    signed = bool(a.device or kept()['last'])
    if k in ('face', 'theme') and signed and not a.here:
        q = pack(p, k)
        q.update(show=a.show or '', at=a.at)
        if a.size or not a.glass:
            q.update(w=w, h=h)
        out.write_bytes(Device(a.device).ask('/api/own/picture', q))
    else:
        if not shutil.which('go'):
            raise Stop({'face': 'Sign in to a device, and it draws the picture: igor.py login <address>. Without one this needs Go (https://go.dev/dl/).',
                        'sounds': 'Their picture needs Go (https://go.dev/dl/). A screenshot of them in any sound program does as well.',
                        'panel': 'Its picture with a made-up home needs Go (https://go.dev/dl/). Without it, take one in Igor Hub, and look that no name of your home is on it.'}
                       .get(k, 'Sign in to a device first: igor.py login <address>'))
        cmd = ['go', 'run', './cmd/igorface', '-o', str(out.resolve()), '-at', a.at, '-size', f'{w}x{h}', '-page', str(a.page)] + (['-show', a.show] if a.show else []) + [str(p)]
        r = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
        if r.returncode:
            raise Stop(r.stdout.strip() or r.stderr.strip())
    print(f'{out}: open it and look at it')


def screen(a):
    out = Path(a.out or 'screen.png')
    out.write_bytes(Device(a.device).ask('/api/screen.png'))
    print(f'{out}. It shows a real home: it is not for sharing.')


# The gallery

def measure(p):
    """Width and height of a PNG, JPEG or WebP, and whether it carries hidden details."""
    b = p.read_bytes()
    hidden = b'Exif\0' in b or b'eXIf' in b or b'EXIF' in b[:200000] and b[:4] == b'RIFF'
    if b[:8] == b'\x89PNG\r\n\x1a\n':
        return (*struct.unpack('>II', b[16:24]), hidden)
    if b[:4] == b'RIFF' and b[8:12] == b'WEBP':
        if b[12:16] == b'VP8X':
            return 1 + int.from_bytes(b[24:27], 'little'), 1 + int.from_bytes(b[27:30], 'little'), hidden
        if b[12:16] == b'VP8L':
            n = int.from_bytes(b[21:25], 'little')
            return 1 + (n & 0x3fff), 1 + (n >> 14 & 0x3fff), hidden
        w, h = struct.unpack('<HH', b[26:30])
        return w & 0x3fff, h & 0x3fff, hidden
    if b[:2] == b'\xff\xd8':
        i = 2
        while i + 9 < len(b):
            n = struct.unpack('>H', b[i + 2:i + 4])[0]
            if b[i + 1] in (0xc0, 0xc1, 0xc2):
                h, w = struct.unpack('>HH', b[i + 5:i + 9])
                return w, h, hidden
            i += 2 + n
    raise Stop(f'{p.name} is no PNG, JPEG or WebP')


def shot_of(p):
    return next((p / n for n in SHOTS if (p / n).is_file()), None)


def problems(p):
    """What keeps a folder from being shared."""
    out = []
    try:
        k = kind_of(p)
    except Stop as e:
        return [str(e)]
    if not re.fullmatch(r'[a-z0-9][a-z0-9-]{0,35}', p.name):
        out.append('the folder is named with small letters, numbers and dashes, up to 36')
    about = {}
    try:
        about = read(p / 'about.json')
    except (OSError, Stop) as e:
        out.append('about.json is missing' if isinstance(e, OSError) else str(e))
    if about:
        for f, most in (('name', 40), ('by', 60), ('about', 300), ('license', 20)):
            if not isinstance(about.get(f), str) or not 0 < len(about[f].strip()) <= most:
                out.append(f'about.json: "{f}" is 1 to {most} letters')
        if about.get('license') not in LICENSES:
            out.append('about.json: "license" is one of ' + ', '.join(LICENSES))
        if set(about) - {'name', 'by', 'about', 'license', 'credits'}:
            out.append('about.json has only name, by, about, license and credits')
    shot = shot_of(p)
    if not shot:
        out.append('there is no screenshot. Nothing is shared without one: igor.py picture ' + p.name)
    else:
        try:
            w, h, hidden = measure(shot)
            if max(w, h) < 640 or min(w, h) < 300 or max(w, h) > 2600:
                out.append(f'{shot.name} is {w} by {h}: 640 to 2600 on its long side')
            if hidden:
                out.append(f'{shot.name} carries hidden details, such as where it was taken. Take a screenshot of it, and use that')
        except (Stop, struct.error, IndexError):
            out.append(f'{shot.name} is no PNG, JPEG or WebP')
        if shot.stat().st_size > MOST_SHOT:
            out.append(f'{shot.name} is larger than {MOST_SHOT >> 10} KB')
    total = 0
    for f in sorted(p.rglob('*')):
        if f.is_dir() or f.is_symlink():
            out.append(f'{f.name}: only plain files, no folders and no links')
            continue
        total += f.stat().st_size
        x = f.suffix.lower()
        if x not in ALLOWED:
            out.append(f'{f.name}: files of this kind do not belong here')
        elif x in ('.ttf', '.otf'):
            if f.name not in (about.get('credits') or {}):
                out.append(f'{f.name}: say under "credits" in about.json whose font it is, and its license')
            if not any(q.suffix == '.txt' for q in p.iterdir()):
                out.append(f'{f.name}: put the license of the font beside it, as a .txt')
        elif x in ('.json', '.yaml', '.md', '.txt') and not f.name.startswith('OFL'):
            for n, line in enumerate(f.read_text(encoding='utf-8', errors='replace').splitlines(), 1):
                out += [f'{f.name}, line {n}: it looks like {what}' for what, is_ in PRIVATE if re.search(is_, line)]
    if total > MOST:
        out.append(f'it is {total / (1 << 20):.1f} MB: there can be {MOST >> 20}')
    if k != 'panel' and about:
        try:
            name = read(p / KINDS[k][1]).get('name')
            if name != about.get('name'):
                out.append(f'it is called "{name}" in {KINDS[k][1]} and "{about.get("name")}" in about.json')
        except Stop as e:
            out.append(str(e))
    return out


def items(k):
    d = GALLERY / KINDS[k][0]
    return sorted((p for p in d.iterdir() if p.is_dir()), key=lambda p: p.name) if d.is_dir() else []


def check(a):
    all_ = [folder(f) for f in a.folders] or [p for k in KINDS for p in items(k)]
    bad = False
    for p in all_:
        out = problems(p)
        bad = bad or bool(out)
        print(f'{shown(p)}: ' + ('\n  '.join([''] + out) if out else 'ready to share'))
    if shutil.which('go') and not a.quick:  # what only Igor itself can tell: whether it can be drawn
        r = subprocess.run(['go', 'run', './cmd/igorface', *map(str, all_)], cwd=ROOT, capture_output=True, text=True)
        bad = bad or r.returncode != 0
        print(r.stdout.strip() if r.returncode else 'Igor can read and draw ' + ('it.' if len(all_) == 1 else 'all of them.'))
    elif not a.quick:
        print('Whether Igor can draw it was not checked here, for that needs Go. igor.py picture asks your device.')
    if bad:
        sys.exit(1)


TITLES = {'face': ('Faces', 'Home screens and screensavers', 'face'), 'theme': ('Themes', 'Colors for everything Igor draws', 'theme'),
          'sounds': ('Sounds', 'What Igor sounds like', 'sound set'), 'panel': ('Panels', 'Pages to control a room', 'panel')}
MADE = '<!-- Written by igor.py index. Change about.json, and not this. -->\n\n'


def cell(s):
    return s.replace('|', '\\|').replace('<', '&lt;').replace('\n', ' ')


def prompt(p, k):
    return f'Put the Igor {TITLES[k][2]} gallery/{KINDS[k][0]}/{p.name} from https://github.com/bruhautomation/igor on my device.'


def grid(k, up):
    """Every item with its picture, two in a row."""
    cells = []
    for p in items(k):
        b, s, at = read(p / 'about.json'), shot_of(p), f'{up}{p.name}/'
        cells.append(f'[<img src="{at}{s.name if s else ""}" width="400" alt="{cell(b["name"])}">]({at})<br>**[{cell(b["name"])}]({at})** by {cell(b["by"])}<br>{cell(b["about"])}')
    if not cells:
        return 'None yet. Yours could be the first.\n'
    cells += [''] * (len(cells) % 2)
    return '| | |\n|:---:|:---:|\n' + ''.join(f'| {x} | {y} |\n' for x, y in zip(cells[::2], cells[1::2]))


def pages():
    out = {}
    top = MADE + '''# Gallery

Faces, themes, sounds and panels for Igor. Look around, and ask your AI agent to put one on your device:

> Put the Igor face gallery/faces/rings from https://github.com/bruhautomation/igor on my device.

Any agent that can run commands on your computer does: Claude Code, Codex, OpenCode or another. It needs this repository and Python, and no cable:
your device only has to be in the same network. [How it is done](../skills/customize-igor/SKILL.md), also by hand.

**Make your own:** *"Make me an Igor home screen with a large clock and our calendar."* The same skill has all an agent needs.
**Share it:** *"Share my Igor face."* A screenshot is required. [What belongs here](../skills/customize-igor/references/sharing.md).

'''
    for k, (d, f) in KINDS.items():
        title, line, one = TITLES[k]
        top += f'## [{title}]({d}/)\n\n{line}.\n\n{grid(k, d + "/")}\n'
        out[GALLERY / d / 'README.md'] = MADE + f'# {title}\n\n{line}. [All of the gallery](../README.md)\n\n{grid(k, "")}'
        for p in items(k):
            b, s = read(p / 'about.json'), shot_of(p)
            t = MADE + f'# {b["name"]}\n\n{b["about"]}\n\n' + (f'<img src="{s.name}" width="800" alt="{cell(b["name"])}">\n\n' if s else '')
            if k == 'face':
                use = read(p / f).get('use', [])
                t += 'For the ' + ' and the '.join({'home': 'home screen', 'screensaver': 'screensaver'}.get(u, u) for u in use) + '.' + (' It has a layout of its own for an upright screen.' if read(p / f).get('tall') else '') + '\n\n'
            t += f'Tell your AI agent:\n\n> {prompt(p, k)}\n\n'
            if k == 'panel':
                t += f'Or by hand: copy [{f}]({f}) into **Igor › Panels › Edit as text** in Home Assistant, and change the names of things to your own.\n\n'
            else:
                t += f'Or by hand, in the folder of this repository:\n\n```\npython skills/customize-igor/scripts/igor.py login <address of the device>\npython skills/customize-igor/scripts/igor.py use {p.name}\n```\n\n'
            t += f'By {b["by"]}. License: {b["license"]}.' + ''.join(f' {n}: {c}.' for n, c in (b.get('credits') or {}).items()) + f' [All {title.lower()}](../README.md)\n'
            out[p / 'README.md'] = t
    out[GALLERY / 'README.md'] = top.rstrip() + '\n'
    return out


def index(a):
    old = [p for p, t in pages().items() if not p.is_file() or p.read_text(encoding='utf-8') != t]
    if a.check:
        if old:
            raise Stop('Not up to date: ' + ', '.join(map(shown, old)) + '. Run igor.py index')
        print('The pages of the gallery are up to date.')
        return
    for p, t in pages().items():
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(t, encoding='utf-8', newline='\n')
    print(f'{len(old)} pages were written.')


def new(a):
    d, f = KINDS[a.kind]
    to = GALLERY / d / a.id
    if not re.fullmatch(r'[a-z0-9][a-z0-9-]{0,35}', a.id):
        raise Stop('An id is small letters, numbers and dashes, up to 36.')
    if to.exists():
        raise Stop(f'{shown(to)} is there already.')
    of = GALLERY / d / (a.of or {'face': 'rings', 'theme': 'deep-sea', 'sounds': 'glass-bells', 'panel': 'movie-night'}[a.kind])
    if not of.is_dir():
        raise Stop(f'There is no {shown(of)}.')
    shutil.copytree(of, to, ignore=shutil.ignore_patterns('README.md', *SHOTS))
    name = a.id.replace('-', ' ').capitalize()
    b = read(to / 'about.json')
    b.update(name=name, by='', about='')
    (to / 'about.json').write_text(json.dumps(b, indent=2, ensure_ascii=False) + '\n', encoding='utf-8')
    if a.kind != 'panel':
        t = (to / f).read_text(encoding='utf-8')
        (to / f).write_text(re.sub(r'("name": )"[^"]*"', lambda m: m[1] + json.dumps(name), t, count=1), encoding='utf-8')
    print(f'{shown(to)}, made from {of.name}. Change {f}, then look: igor.py picture {a.id}')


def share(a):
    p = folder(a.folder)
    out = problems(p)
    if out:
        raise Stop(f'{shown(p)} is not ready:\n  ' + '\n  '.join(out))
    k, b = kind_of(p), read(p / 'about.json')
    print(f'This would be public, for everybody and for good:\n\n  {b["name"]}, a {TITLES[k][2]} by {b["by"]}\n  {b["about"]}\n  License: {b["license"]}\n')
    files = [f for f in sorted(p.iterdir()) if f.name != 'README.md']
    for f in files:
        print(f'  {f.name}, {f.stat().st_size / 1024:.0f} KB')
    to = ROOT / 'backups' / f'{p.name}.zip'
    to.parent.mkdir(exist_ok=True)
    with zipfile.ZipFile(to, 'w', zipfile.ZIP_DEFLATED) as z:
        for f in files:
            z.write(f, f'{p.name}/{f.name}')
    link = FORM + '?' + urllib.parse.urlencode({'template': 'gallery.yml', 'title': f'Gallery: {b["name"]}', 'kind': TITLES[k][0], 'name': b['name'], 'by': b['by'], 'about': b['about'], 'license': b['license']})
    print(f'''
Show the person this list and {shot_of(p)}, and ask whether it may be public. Without a yes, stop here.

With git and a GitHub account, a pull request:
  a branch of its own with only {shown(p)}, after: igor.py index
  title "Gallery: {b["name"]}", and the screenshot in the text

Without git, this form. The person drags two files into it, and presses the button:
  {shot_of(p)}
  {to}
  {link}''')


def main(argv=None):
    a = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    s = a.add_subparsers(dest='do', required=True, metavar='command')

    def sub(name, f, *args, device=True):
        q = s.add_parser(name)
        q.set_defaults(f=f)
        for n, o in args:
            q.add_argument(*n.split(), **o)
        if device:
            q.add_argument('--device')
    one = ('folder', {})
    sub('login', login, ('address', {}), ('--code', {}), device=False)
    sub('list', list_)
    sub('picture', picture, one, ('-o --out', {}), ('--show', {}), ('--at', {'default': '10:08'}), ('--size', {}), ('--page', {'type': int, 'default': 1}),
        ('--glass', {'action': 'store_true', 'help': "as large as the device's own screen"}), ('--here', {'action': 'store_true', 'help': 'on this computer, with Go'}))
    sub('put', put, one)
    sub('use', lambda a: put(a, True), one, ('--home', {'action': 'store_true'}), ('--saver', {'action': 'store_true'}))
    sub('undo', undo)
    sub('remove', remove, one)
    sub('screen', screen, ('-o --out', {}))
    sub('new', new, ('kind', {'choices': KINDS}), ('id', {}), ('--from', {'dest': 'of'}), device=False)
    sub('check', check, ('folders', {'nargs': '*'}), ('--quick', {'action': 'store_true', 'help': 'without Go'}), device=False)
    sub('index', index, ('--check', {'action': 'store_true'}), device=False)
    sub('share', share, one, device=False)
    a = a.parse_args(argv)
    try:
        a.f(a)
    except Stop as e:
        sys.exit(str(e))


if __name__ == '__main__':
    main()
