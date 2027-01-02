#!/usr/bin/env python3
"""Puts Igor on the device that is plugged in.

    python install.py                       finds the device, says what will happen, asks, and does it
    python install.py --check               only says which device it is and what comes next
    python install.py --devices             which devices it can install on

    --wifi <name>       the Wi-Fi network. The password is asked for, or taken from IGOR_WIFI_PASSWORD
    --file <file>       an image you built yourself (tools/build), instead of the newest one from GitHub
    --device <serial>   which one, when several are plugged in; or its port, such as COM5
    --as <device>       which kind it is, for a microcontroller that does not say so itself; its name in devices/
    --yes               does not ask before it erases the device
    --forget            keeps nothing: neither the settings of an Igor that is there, nor the Wi-Fi it knows

It needs Python 3.8 and nothing else; for a device with a microcontroller it gets Espressif's tool by itself. On a device whose maker locked it, the lock comes off first: --check says how.
The easy way is to let Claude Code do all of it: see the README.
"""
import argparse, getpass, gzip, hashlib, io, json, os, platform, re, shutil, subprocess, sys, tarfile, tempfile, time, urllib.request, zipfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE / 'tools'))
import usbconsole  # noqa: E402
RELEASES = 'https://api.github.com/repos/bruhautomation/igor/releases/latest'
TOOLS = 'https://dl.google.com/android/repository/platform-tools-latest-%s.zip'
HOME = Path.home() / '.igor'
IDS = ['/proc/idme/device_type_id', '/proc/device-tree/idme/device_type_id/value']    # the same, on an older kernel and on a newer one
# The maker's own word for a model is on its vendor partition, whatever runs: a recovery system says something else.
MODEL = '''L=/dev/.igor-look; mkdir -p $L; for v in $(ls -d /dev/block/by-name/vendor /dev/block/*/by-name/vendor /dev/block/platform/*/by-name/vendor 2>/dev/null | head -1); do
mount -t ext4 -o ro,noload $v $L; done 2>/dev/null; cat /vendor/build.prop $L/build.prop 2>/dev/null | sed -n 's/^ro\\.product.*model=//p' | sort -u; umount $L 2>/dev/null; rmdir $L 2>/dev/null'''
SAVE = ['recovery', 'boot', 'boot_a', 'boot_b', 'misc', 'MISC', 'para', 'persist', 'nvram', 'nvdata', 'nvcfg', 'expdb']    # what a device cannot get back from anywhere else


def fail(why, then=''):
    sys.exit('\nIt stopped: %s\n%s' % (why, then))


def known():
    """The devices, from their own folders: id, name, how each says what it is, and whether there is an installer."""
    out = []
    for f in sorted(HERE.glob('devices/*/device.yaml')):
        t = f.read_text(encoding='utf-8')
        m = re.search(r'^known_as: *\{ *file: *(\S+?), *is: *(\S+?) *\}', t, re.M)
        n = re.search(r'^known_as: *\{ *model: *([\w-]+) *\}', t, re.M)    # an Android that says it by itself
        u = re.search(r'^known_as: *\{ *usb: *"([0-9a-f:]+)", *chip: *([\w-]+), *firmware: *(.+?) *\}', t, re.M)    # a microcontroller: no system to ask
        out.append({'id': f.parent.name, 'name': re.search(r'^name: *(.+)', t, re.M).group(1).strip(), 'file': m and m.group(1), 'is': m and m.group(2) or n and n.group(1),
                    'usb': u and u.group(1), 'chip': u and u.group(2), 'firmware': u and u.group(3),
                    'ready': (f.parent / 'install.md').exists(), 'page': 'devices/%s/README.md' % f.parent.name})
    return out


# --- Ways to a device: each can run a command as root, and send and fetch a file.

class Adb:
    """A recovery system, or a maker's Android that lets root in."""

    def __init__(self, adb, serial):
        self.cmd = [adb, '-s', serial]
        self.serial = serial
        self.su = self._run('id')[0].find('uid=0') < 0

    def _run(self, command, seconds=60):
        r = subprocess.run(self.cmd + ['shell', '(' + command + '\n); echo "=$?"'], stdin=subprocess.DEVNULL, capture_output=True, timeout=seconds)
        out = r.stdout.decode('utf-8', 'replace').replace('\r\n', '\n')
        m = re.search(r'=(\d+)\s*$', out)
        return (out[:m.start()], int(m.group(1))) if m else (out + r.stderr.decode('utf-8', 'replace'), 1)

    def run(self, command, seconds=60):
        return self._run("su -c '%s'" % command.replace("'", "'\\''") if self.su else command, seconds)

    def put(self, here, away):
        between = '/data/local/tmp/igor' if self.su else away
        subprocess.run(self.cmd + ['push', str(here), between], check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        if self.su:
            self.run('mv %s %s' % (between, away))

    def get(self, away, here):
        with open(here, 'wb') as f:
            subprocess.run(self.cmd + ['exec-out', "su -c 'cat %s'" % away if self.su else 'cat ' + away], stdout=f, check=True)


class Usb:
    """The console that Igor, and many a small Linux, offers over the cable."""

    def __init__(self, serial):
        self.serial = serial

    def _open(self):
        return usbconsole.Console(self.serial)

    def run(self, command, seconds=60):
        with self._open() as c:
            return c.run(command, seconds)

    def put(self, here, away):
        with self._open() as c:
            c.put(str(here), away)

    def get(self, away, here):
        with self._open() as c:
            c.get(away, str(here))


class Chip:
    """A microcontroller on a serial port. Espressif's own tool reads and writes it: it gets a place of its own, once."""

    def __init__(self, port, python):
        self.port, self.python = port, python

    @staticmethod
    def tool():
        env = HOME / 'esptool'
        python = env / ('Scripts/python.exe' if os.name == 'nt' else 'bin/python')
        if not (env / 'ready').exists():
            print("Getting Espressif's tool for such devices (esptool), into %s" % env)
            try:
                subprocess.run([sys.executable, '-m', 'venv', '--clear', str(env)], check=True)
                subprocess.run([str(python), '-m', 'pip', 'install', '-q', '--disable-pip-version-check', 'esptool>=5,<6', 'pyserial'], check=True)
            except (OSError, subprocess.CalledProcessError):
                fail('Espressif\'s tool could not be installed.', 'It needs Python 3.10 or newer, and the internet. On Linux: also the package python3-venv.')
            (env / 'ready').write_text('')
        return str(python)

    def do(self, *args, quiet=False, **more):
        """Runs one of the commands of tools/install-esp.py."""
        cmd = [self.python, str(HERE / 'tools' / 'install-esp.py'), args[0], '--port', self.port] + [str(a) for a in args[1:]]
        return subprocess.run(cmd, stdout=subprocess.PIPE if quiet else None, stderr=subprocess.STDOUT if quiet else None, text=True, **more)

    def says(self):
        """Its processor, and the names in its firmware."""
        r = self.do('which', quiet=True, timeout=120)
        m = re.search(r'^chip=(.*)\nnames=(.*)$', r.stdout, re.M)
        return (m.group(1), m.group(2).split()) if m else ('', [])


def chips(args, devices):
    """Microcontrollers on the cable that are one of ours: (way, port, state, device)."""
    ids = {d['usb'] for d in devices if d['usb']}
    ports = [p for p in usbconsole.serial_ports(ids) if not args.device or p == args.device]
    out = []
    for port in ports:
        way = Chip(port, Chip.tool())
        chip, names = way.says()
        hits = [d for d in devices if d['chip'] == chip and any(n == 'Igor.' + d['id'] or n.startswith(d['firmware']) for n in names)]
        if not hits and args.kind:
            hits = [d for d in devices if d['chip'] == chip and d['id'] == args.kind]
        for d in hits:
            out.append((way, port, 'igor' if 'Igor.' + d['id'] in names else 'firmware', d))
        if chip and not hits:
            could = [d for d in devices if d['chip'] == chip]
            print('On %s is a device with an %s that does not say what it is%s.' % (port, chip, ': ' + names[0] if names else ''))
            for d in could:
                print('  If it is the %s: --as %s' % (d['name'], d['id']))
    return out


def adb_tool(fetch):
    """Google's own tool for speaking to such devices: the one that is there, or its newest version."""
    name = 'adb.exe' if os.name == 'nt' else 'adb'
    ours = HOME / 'platform-tools' / name
    found = shutil.which('adb') or (str(ours) if ours.exists() else None)
    for root in (os.environ.get('ANDROID_HOME'), os.environ.get('ANDROID_SDK_ROOT')):
        if not found and root and (Path(root) / 'platform-tools' / name).exists():
            found = str(Path(root) / 'platform-tools' / name)
    if found or not fetch:
        return found
    url = TOOLS % {'Windows': 'windows', 'Darwin': 'darwin'}.get(platform.system(), 'linux')
    print("Getting Google's platform tools (adb) from dl.google.com, about 8 MB, into %s" % HOME)
    with urllib.request.urlopen(url, timeout=60) as r:
        with zipfile.ZipFile(io.BytesIO(r.read())) as z:
            z.extractall(HOME)
    if os.name != 'nt':
        for f in (HOME / 'platform-tools').iterdir():
            f.chmod(0o755)
    return str(ours)


def plugged_in(adb):
    """What is there: (way to it, or None; its serial; what it is in)."""
    said = {}
    if adb:
        for i in range(2):      # just started, adb needs a moment to see what is there
            r = subprocess.run([adb, 'devices'], capture_output=True, text=True, timeout=30)
            said = dict(re.findall(r'^(\S+)\t(\w+)$', r.stdout, re.M))
            if said:
                break
            time.sleep(2)
    try:
        consoles = usbconsole.there()
    except OSError:
        consoles = []
    # A recovery system and Igor's own console can look the same on the cable: what answers adb is not a console.
    ready = [s for s in said if said[s] in ('device', 'recovery')]
    out = [(lambda s=s: Adb(adb, s), s, said[s]) for s in ready]
    out += [(lambda s=s: Usb(s), s, 'console') for s in consoles if s not in ready]
    return out + [(None, s, said[s]) for s in said if s not in ready and s not in consoles]


def which(way, devices):
    """Which of the devices it is, by its own word."""
    out, _ = way.run("for f in %s; do tr -d '\\0' < $f; echo; done 2>/dev/null" % ' '.join(sorted({d['file'] for d in devices if d['file']} | set(IDS))) + '; ' + MODEL, 20)
    for d in devices:
        if d['is'] and d['is'] in out.split():
            return d
    return None


def find(args, devices):
    adb = adb_tool(fetch=True)
    seen = plugged_in(adb)
    if args.device:
        seen = [s for s in seen if s[1] == args.device]
    ours, others = [], []
    for way, serial, state in seen:
        try:
            w = way() if way else None
            d = which(w, devices) if w else None
        except (OSError, TimeoutError, subprocess.SubprocessError, SystemExit):
            w = d = None
        (ours if d else others).append((w, serial, state, d))
    ours += chips(args, devices)
    if len(ours) > 1:
        fail('several devices are plugged in:\n' + '\n'.join('  %s  %s' % (o[1], o[3]['name']) for o in ours), 'Unplug all but one, or say which with --device.')
    if not ours and any(o[2] == 'unauthorized' for o in others):
        fail('a device is plugged in that does not trust this computer yet.', 'An Echo only lets in the computer that unlocked it: use that one, or start its recovery system, as its guide in devices/ says.\nA device with a screen asks there: say yes.')
    if not ours:
        print('No device that Igor could be put on answers%s.\n' % (', though something is plugged in' if others else ''))
        print('- Is the cable one that carries data? Many only charge. Plug it straight into the computer.')
        print('- A device with its maker\'s software is locked: that comes off first, once. How, for each:\n')
        for d in devices:
            if d['ready']:
                print('    %-34s devices/%s/install.md' % (d['name'], d['id']))
        print('\nAnything else: open this folder in Claude Code and say what you have.')
        sys.exit(2)
    return ours[0]


# --- Installing

def image(args, d):
    """The file to install, checked."""
    if args.file:
        return Path(args.file)
    name = 'igor-%s.%s' % (d['id'], 'bin' if d['chip'] else 'tar.gz')
    print('Getting the newest Igor from GitHub')
    ask = urllib.request.Request(RELEASES, headers={'User-Agent': 'igor-installer', 'Accept': 'application/vnd.github+json'})
    try:
        with urllib.request.urlopen(ask, timeout=30) as r:
            files = {a['name']: a['browser_download_url'] for a in json.load(r)['assets']}
        if name not in files or 'SHA256SUMS' not in files:
            fail('the newest version has no file for the %s yet.' % d['name'], 'Build one: tools/build%s, then --file out/%s' % ('-esp devices/%s out' % d['id'] if d['chip'] else ' %s out' % d['id'], name))
        with urllib.request.urlopen(files['SHA256SUMS'], timeout=30) as r:
            sums = dict(reversed(l.split()) for l in r.read().decode().splitlines() if l.strip())
        HOME.mkdir(exist_ok=True)
        there = HOME / name
        with urllib.request.urlopen(files[name], timeout=60) as r, open(there, 'wb') as f:
            shutil.copyfileobj(r, f)
    except OSError as e:
        fail('GitHub did not give the file: %s' % e, 'Try again later, or download it by hand and use --file.')
    if hashlib.sha256(there.read_bytes()).hexdigest() != sums.get(name):
        fail('the file did not arrive whole.', 'Try again.')
    return there


def save(way, d, serial):
    """Copies what only this unit has to this computer."""
    to = HERE / 'backups' / ('%s-%s' % (d['id'], time.strftime('%Y%m%d-%H%M%S')))
    to.mkdir(parents=True)
    out, _ = way.run('for d in /sys/class/block/*; do n=$(sed -n s/^PARTNAME=//p $d/uevent); [ -n "$n" ] && echo "$n ${d##*/} $(cat $d/size)"; done')
    parts = {m[0]: (m[1], int(m[2]) * 512) for m in re.findall(r'^(\S+) (\S+) (\d+)$', out, re.M)}
    for name in SAVE:
        if name not in parts or parts[name][1] > 80 << 20:
            continue
        node, size = parts[name]
        out, code = way.run('for p in /dev/block/%s /dev/%s; do [ -b $p ] && { gzip -1c < $p > /dev/igor-save && sha256sum < $p; break; }; done' % (node, node), 120)
        want = re.search(r'\b[0-9a-f]{64}\b', out)
        file = to / (name + '.img.gz')
        way.get('/dev/igor-save', file)
        way.run('rm -f /dev/igor-save')
        with gzip.open(file) as f:
            if not want or hashlib.sha256(f.read()).hexdigest() != want.group(0):
                fail('the copy of %s is not like the original.' % name, 'Nothing was changed. Try another cable or port.')
        print('  saved %s' % name)
    (to / 'README.txt').write_text('What was in the start-up partitions of a %s before Igor. Keep it, and keep it to yourself:\nit belongs to this one unit.\nSerial number: %s\n' % (d['name'], serial))
    return to


def wifi_settings(args, way):
    """The file with the network, or nothing when the device knows it already."""
    if not args.wifi and not args.forget:
        out, _ = way.run("grep -ls '^[[:space:]]*network=' /data/wifi/wpa.conf /data/*/wpa_supplicant.conf /data/misc/wifi/wpa_supplicant.conf")
        if '/data' in out:
            print('It keeps the Wi-Fi it knows. (Another one: --wifi <name>)')
            return None
    name = args.wifi or input('\nThe name of your Wi-Fi network (empty to choose it later, from a phone): ').strip()
    if not name:
        print('It opens a Wi-Fi network of its own when it starts, named after the device. Join that with a phone.')
        return None
    word = os.environ.get('IGOR_WIFI_PASSWORD') or getpass.getpass('Its password (it does not show while you type; empty for none): ')
    if len(name.encode()) > 32:
        fail('that is no name for a network.')
    if word and not 8 <= len(word) <= 63:
        fail('a Wi-Fi password has 8 to 63 characters.')
    key = 'key_mgmt=NONE'
    if word:    # as the network itself keeps it, so that no character can be taken wrongly
        key = 'psk=%s' % hashlib.pbkdf2_hmac('sha1', word.encode(), name.encode(), 4096, 32).hex()
    return 'network={\n ssid=%s\n scan_ssid=1\n %s\n}\n' % (name.encode().hex(), key)


def named(version, os_):
    """Igor and Igor OS as people see them: docs/WHATS-WHAT.md."""
    return 'Igor %s' % version + (' on Igor OS %s' % os_.split('.')[0] if os_ else '')


def install(args, way, serial, state, d):
    if not d['ready'] and not args.file:    # with a file of one's own: somebody is the first to try
        fail('there is no installer for the %s yet.' % d['name'], 'See %s, or let Claude Code look at it.' % d['page'])
    file = image(args, d)
    with tarfile.open(file) as t:
        version = t.extractfile('./version').read().decode().strip()
        os_ = t.extractfile('./os').read().decode().strip() if './os' in t.getnames() else ''    # not in a file from before Igor OS 1
        ids = t.extractfile('./ids').read().decode().split()
    if d['is'] not in ids:
        fail('that file is for another device.')
    print('\n%s, over its %s.\n' % (d['name'], {'console': 'USB console', 'recovery': 'recovery system'}.get(state, 'Android')))
    has, _ = way.run('[ -f /opt/igor/device/install ] && [ ! -e /data/igor-os/arrived ] && cat /opt/igor/version && cat /opt/igor/os 2>/dev/null')
    has, _, had = has.strip().partition('\n')
    if has == version and had.strip() == os_:
        sys.exit('It runs %s already. There is nothing to do.' % named(version, os_))
    if has:
        print('It came with %s, and gets %s. Its settings stay. If the new one does not run, the one before comes back by itself.' % (named(has, had.strip()), named(version, os_)))
    else:
        print('%s goes on it. What is on it now is erased, once Igor has shown that it runs. If it does not\nrun, the device goes back to what it has now, by itself.' % named(version, os_))
    if not args.yes and input('\nGo ahead? [y/N] ').strip().lower() not in ('y', 'yes'):
        sys.exit('Nothing was changed.')
    wifi = wifi_settings(args, way)
    print('\n1. Saving what only this device has')
    print('  in %s' % save(way, d, serial))
    print('2. Sending Igor')
    out, code = way.run('mount | grep -q " /data " || mount /data; rm -rf /data/igor-new; mkdir -p /data/igor-new && echo ready')
    if 'ready' not in out:
        fail('its storage cannot be written to.', 'In the recovery system: Wipe, Format Data, then once more.\n' + out)
    if args.forget:
        way.run('rm -rf /data/igor /data/igor-app /data/wifi')
    way.put(file, '/data/igor-new/all.tar.gz')
    if wifi:
        with tempfile.TemporaryDirectory() as t:
            f = Path(t) / 'wifi'
            f.write_text(wifi, newline='\n')
            way.put(f, '/data/igor-new/wifi')
    print('3. Putting it in place')
    out, code = way.run('cd /data/igor-new && gunzip -c all.tar.gz | tar xf - && rm all.tar.gz && sh ./takeover %s; e=$?; rm -f /data/igor-new/wifi; exit $e' % ('/data/igor-new/wifi' if wifi else ''), 400)
    if code or 'DONE' not in out:
        fail('the device says:\n' + out, 'It still has what it had.')
    print('4. It restarts. Leave it plugged in: the first start takes two or three minutes.')
    return version


def install_chip(args, way, state, d):
    """The same for a microcontroller: Igor is its firmware, and there is no second system to go back to."""
    if state == 'igor' and not args.forget:
        sys.exit('The %s runs Igor already. New versions come over Wi-Fi: Update, in Igor Hub or in Home Assistant.\nTo start over with it, settings and all: --forget' % d['name'])
    file = image(args, d)
    print('\n%s, on %s.\n' % (d['name'], way.port))
    print('Igor becomes its firmware. What is on it now is erased, the Wi-Fi it knows as well. A copy of all of it is saved first,\nso that it can go back: %s' % d['page'])
    if not args.yes and input('\nGo ahead? [y/N] ').strip().lower() not in ('y', 'yes'):
        sys.exit('Nothing was changed.')
    name = args.wifi or input('\nThe name of your Wi-Fi network (2.4 GHz): ').strip()
    word = os.environ.get('IGOR_WIFI_PASSWORD') or getpass.getpass('Its password (it does not show while you type; empty for none): ')
    if not name or len(name.encode()) > 32:
        fail('that is no name for a network.')
    to = HERE / 'backups' / ('%s-%s' % (d['id'], time.strftime('%Y%m%d-%H%M%S')))
    print('\n1. Saving all that is on it, twice, to compare. A minute or two')
    if way.do('backup', '--out', to).returncode:
        fail('there is no good copy of it.', 'Nothing was changed. Try another cable or port.')
    (to / 'README.txt').write_text('All that was on a %s before Igor. Keep it to yourself: a Wi-Fi password can be in it.\n' % d['name'])
    print('2. Writing Igor. Leave it plugged in')
    if way.do('write', '--backup', to, file).returncode:
        fail('it was not written whole.', 'Run this again. The device can always be written again over USB.')
    print('3. Telling it your Wi-Fi')
    if way.do('wifi', '--name', name, env=dict(os.environ, IGOR_WIFI_PASSWORD=word)).returncode:
        fail('it runs Igor, but is not on your Wi-Fi.', 'Once more, only this: tools/install-esp.py wifi --port %s --name "<network>"' % way.port)
    print('\nDone. Open Igor Hub in Home Assistant: it is under New on your network.\nWithout Igor Hub: Settings, Devices & services, Discovered.')


def watch(serial):
    """Waits for it to come up, where the cable says so."""
    t0, was = time.time(), ''
    while time.time() - t0 < 600:
        time.sleep(5)
        try:
            out, _ = Usb(serial).run('echo "now $(cat /opt/igor/version 2>/dev/null) / $(ls /data/igor-os/try 2>/dev/null) / $(cat /data/igor-os/failed 2>/dev/null) / $(ifconfig wlan0 2>/dev/null | sed -n "s/.*inet addr:\\([0-9.]*\\).*/\\1/p")"', 15)
        except (OSError, TimeoutError, SystemExit):
            continue
        m = re.search(r'now (\S*) / (\S*) / (\S*) / (\S*)', out)
        if not m:
            continue
        version, trial, failed, address = m.groups()
        if failed:
            fail('%s did not run on it, so it went back to what it had.' % ('Igor ' + failed if failed.startswith('0.') else 'Igor OS ' + failed.split('.')[0]), 'Its record is in /data/igor-os/trial.log on the device. Claude Code can read it.')
        now = 'it runs; it is on your network as %s' % address if address else 'it runs, and joins your Wi-Fi'
        if now != was:
            print('  ' + now, flush=True)
            was = now
        if version and not trial and address:
            return address
    return None


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter, usage=argparse.SUPPRESS)
    for a in 'check', 'devices', 'yes', 'forget':
        p.add_argument('--' + a, action='store_true')
    for a in 'wifi', 'file', 'device':
        p.add_argument('--' + a)
    p.add_argument('--as', dest='kind')
    args = p.parse_args()
    sys.stdout.reconfigure(line_buffering=True, errors='replace')
    devices = known()
    if args.devices:
        for d in devices:
            print('%-36s %s' % (d['name'], 'devices/%s/install.md' % d['id'] if d['ready'] else 'not yet: ' + d['page']))
        return
    way, serial, state, d = find(args, devices)
    if args.check and state == 'igor':
        print('%s. It runs Igor already; new versions come over Wi-Fi.' % d['name'])
        return
    if args.check:
        print('%s, by its %s. It is ready: python install.py' % (d['name'], {'recovery': 'recovery system', 'device': 'own Android', 'firmware': 'own firmware', 'igor': 'Igor'}.get(state, 'USB console')))
        return
    if d['chip']:
        return install_chip(args, way, state, d)
    install(args, way, serial, state, d)
    address = watch(serial)
    if address:
        print('\nDone. Home Assistant finds it by itself: Settings, Devices & services, Discovered.\nIts own page: http://%s' % address)
    else:
        print('\nIt was not seen on the cable again. Look in Home Assistant under Settings, Devices & services: when it runs, it is there.')


if __name__ == '__main__':
    try:
        main()
    except KeyboardInterrupt:
        sys.exit('\nStopped.')
