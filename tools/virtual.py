#!/usr/bin/env python3
"""A device that is not there: an emulated ARM computer with the partitions and the bootloader's habits of a real
one, to try installing, starting and going back without risking one. Needs qemu-system-arm, for 64 bits
qemu-system-aarch64, sgdisk and mke2fs.

    virtual.py <igor-<device>.tar.gz> <kernel folder> [move|broken|again|all]

The kernel folder holds vmlinuz and mods/*.ko (virtio_mmio, virtio_blk, ext4 and what they need), for the
processor of the device.
"""
import gzip, hashlib, io, os, re, shutil, struct, subprocess, sys, tarfile, tempfile, threading, time
from pathlib import Path

HERE = Path(__file__).resolve().parent
PARTS = [('expdb', 4), ('misc', 1), ('boot_a', 16), ('boot_b', 16), ('recovery', 16), ('system_a', 4), ('system_b', 4), ('cache', 300), ('userdata', 1000)]
# An Android tablet of its time: one of each, its message in a partition with another name, and the radio's own on two more.
TABLET = [('expdb', 4), ('para', 1), ('boot', 32), ('recovery', 32), ('vendor', 20), ('nvdata', 8), ('system', 4), ('cache', 300), ('userdata', 1000)]

# Runs before the device's own first program: the drivers of this computer, no devtmpfs as on old kernels, and
# somebody who tells what goes on.
BEFORE = r'''#!/bin/sh
B=/bin/busybox; $B mkdir -p /proc; $B mount -t proc proc /proc
for m in virtio_mmio virtio_blk crc16 crc32c_generic mbcache jbd2 ext4 loop; do [ ! -e /mods/$m.ko ] || $B insmod /mods/$m.ko; done
# Waiting is for real devices.
echo "SETTLE_AFTER=1; $($B sed -n 's/.*vm=\([^ ]*\).*/\1/p' /proc/cmdline)" >> /etc/igor/device.env 2>/dev/null; $B umount /proc
(l=; r=; while $B sleep 2; do
  # A new system stays only when it is back on the network. There is no radio here, so this stands for it.
  [ -n "$r" ] || ! $B pidof igord > /dev/null || { $B ip link set lo up; $B ip route add default dev lo && r=1; }
  # Somebody puts a newer one on over the cable.
  if $B grep -q AGAIN= /etc/igor/device.env && [ -d /data/igor-app/again ] && $B pidof igord > /dev/null; then
    $B sed -i /AGAIN=/d /etc/igor/device.env; $B mount -o remount,rw /data; $B mv /data/igor-app/again /data/igor-new; STAY=1 sh /data/igor-new/takeover > /tmp/again 2>&1
    while read -r x; do echo "VM takeover: $x" > /dev/kmsg; done < /tmp/again; $B sync; $B reboot -f
  fi
  n="system=$($B cat /opt/igor/version 2>/dev/null) from=$($B awk '$2=="/opt"{print $1}' /proc/mounts | $B tr '\n' ' ') try=$($B cat /data/igor-os/try 2>/dev/null) good=$($B cat /data/igor-os/good 2>/dev/null) arrived=$([ -e /data/igor-os/arrived ] && echo yes) name=$($B grep -o 'Testing' /run/igor/settings.json 2>/dev/null | $B head -1) data=$($B ls /data 2>/dev/null | $B tr '\n' ',')"
  [ "$n" = "$l" ] || { l=$n; echo "VM $n" > /dev/kmsg; }; done) &
exec /init
'''
MOUNT = '#!/bin/sh\ncase "$*" in *devtmpfs*) exit 1;; esac\nexec /bin/busybox mount "$@"\n'
# What the device had before: it takes Igor when there is one waiting, and says that it runs.
OLD = r'''#!/bin/sh
/bin/busybox mkdir -p /proc /sys /dev /sbin /usr/bin /usr/sbin; /bin/busybox --install -s; mount -t proc proc /proc; mount -t sysfs sys /sys; mount -t tmpfs dev /dev
mknod /dev/null c 1 3; mknod /dev/kmsg c 1 11; mdev -s; mkdir -p /tmp /data; mount -t tmpfs tmp /tmp
mount -t ext4 /dev/$(basename $(grep -lx PARTNAME=userdata /sys/class/block/*/uevent | xargs dirname)) /data
if [ -e /data/tried ]; then echo "VM OLD SYSTEM is back, left: $(ls /data | tr '\n' ',')" > /dev/kmsg; sync; poweroff -f; fi
: > /data/tried; STAY=1 sh /data/igor-new/takeover > /tmp/out 2>&1; e=$?; while read -r l; do echo "VM takeover: $l" > /dev/kmsg; done < /tmp/out
[ $e = 0 ] || { echo "VM takeover failed" > /dev/kmsg; poweroff -f; }
sync; reboot -f
'''


def boot_image(kernel, ramdisk, cmdline, tree=b''):
    pad = lambda b: b + bytes(-len(b) % 2048)
    if tree:
        h = b'ANDROID!' + struct.pack('<10I', len(kernel), 0x40080000, len(ramdisk), 0x51b00000, 0, 0x40f00000, 0x47880000, 2048, 2, 0)
        return pad((h.ljust(64, b'\0') + cmdline.encode()).ljust(1644, b'\0') + struct.pack('<2IQ', 1660, len(tree), 0x47880000)) + pad(kernel) + pad(ramdisk) + pad(tree)
    h = b'ANDROID!' + struct.pack('<10I', len(kernel), 0x40008000, len(ramdisk), 0x46000000, 0, 0x40f00000, 0x48000000, 2048, 0, 0)
    return pad(h.ljust(64, b'\0') + cmdline.encode()) + pad(kernel) + pad(ramdisk)


class Device:
    def __init__(self, folder, payload, kernel):
        self.d, self.kernel, self.log = Path(folder), Path(kernel), []
        self.disk = self.d / 'disk'
        self.say = 'no=1'
        with tarfile.open(payload) as t:
            os.makedirs(self.d / 'data/igor-new')
            t.extractall(self.d / 'data/igor-new', filter='data')
        new = self.d / 'data/igor-new'
        self.wide = (new / 'busybox').read_bytes()[4] == 2     # 64 bits
        self.tablet = (new / 'chip').is_file() and 'part para' in (new / 'chip').read_text()
        parts = TABLET if self.tablet else PARTS
        self.letters = 'para' if self.tablet else 'misc'
        with open(self.disk, 'wb') as f:
            f.truncate((sum(m for _, m in parts) + 8) << 20)
        args, at = [], 4
        self.at = {}
        for i, (name, mb) in enumerate(parts, 1):
            args += ['-n', '%d:%dM:+%dM' % (i, at, mb), '-c', '%d:%s' % (i, name)]
            self.at[name] = (at << 20, mb << 20)
            at += mb
        subprocess.run(['sgdisk', '-a', '1', *args, str(self.disk)], check=True, stdout=subprocess.DEVNULL)
        if self.tablet:
            self.maker((new / 'ids').read_text().split()[0])
        else:
            (new / 'ids').write_text('')    # this one cannot say what it is
        self.sums()
        self.pack('old', {'init': OLD}, whole=True)
        self.put('recovery', boot_image(b'its own kernel' * 99, (self.d / 'old').read_bytes(), 'old'))
        for p in ['boot'] if self.tablet else ['boot_a', 'boot_b']:
            self.put(p, boot_image(b'the maker\'s kernel' * 99, b'fire', 'fire', b'the maker\'s device tree' * 99 if self.tablet else b''))
        self.message('boot-recovery')
        self.pack('extra', {'vm': BEFORE, 'bin/mount': MOUNT, **{'mods/' + m.name: m for m in (self.kernel / 'mods').glob('*.ko')}})
        data = self.d / 'data'
        for p in 'igor', 'misc/wifi', 'somebody/elses':
            (data / p).mkdir(parents=True, exist_ok=True)
        (data / 'firmware').mkdir()
        for f in 'WIFI_RAM_CODE_8163', 'WMT_SOC.cfg', 'a_hdr.bin':    # there is no radio to give it to
            (data / 'firmware' / f).write_bytes(bytes(64))
        (data / 'misc/wifi/wpa_supplicant.conf').write_text('update_config=1\nnetwork={\n ssid="test"\n psk="testtest"\n}\n')
        with tarfile.open(data / 'igor/state.tgz', 'w:gz') as t:
            b = b'{"device.name":"Testing"}'
            i = tarfile.TarInfo('./settings.json')
            i.size = len(b)
            t.addfile(i, io.BytesIO(b))

    def maker(self, model):
        """What the maker left: the word for the model, the radio's files, and this unit's own from the factory."""
        v, n = self.d / 'vendor', self.d / 'nvdata'
        for f, what in {v / 'build.prop': b'ro.product.vendor.model=Somebody %s\n' % model.encode(), v / 'lib/modules/wmt_drv.ko': bytes(64), v / 'lib/modules/wmt_chrdev_wifi.ko': bytes(64),
                        v / 'firmware/WMT_SOC.cfg': bytes(64), n / 'APCFG/APRDEB/WIFI': bytes(range(1, 200)), n / 'APCFG/APRDEB/BT_Addr': bytes([2, 0, 0, 1, 2, 3, 0, 0])}.items():
            f.parent.mkdir(parents=True, exist_ok=True)
            f.write_bytes(what)
        for p, mb in ('vendor', 20), ('nvdata', 8):
            img = self.d / (p + '.img')
            subprocess.run(['mke2fs', '-q', '-t', 'ext4', '-O', '^metadata_csum,^64bit', '-E', 'root_owner=0:0', '-d', str(self.d / p), str(img), '%dM' % mb], check=True)
            self.put(p, img)

    def sums(self):
        n = self.d / 'data/igor-new'
        (n / 'sums').write_text(''.join('%s  %s\n' % (hashlib.sha256(f.read_bytes()).hexdigest(), f.name) for f in sorted(n.iterdir()) if f.name != 'sums'))

    def ready(self):
        img = self.d / 'data.img'
        subprocess.run(['mke2fs', '-q', '-t', 'ext4', '-O', '^metadata_csum,^64bit', '-E', 'root_owner=0:0', '-d', str(self.d / 'data'), str(img), '%dM' % 1000], check=True)
        self.put('userdata', img)
        img.unlink()

    def pack(self, name, files, whole=False):
        """An archive for the kernel; whole: with the small Linux of the start-up system under it."""
        empty = self.d / 'empty.tar'
        base = empty
        if whole:
            # its tools are the ones of the start-up system in the parcel
            base = self.d / 'base.tar'
            with tarfile.open(base, 'w') as t:
                t.add(self.d / 'data/igor-new/busybox', 'bin/busybox')
                for link in ['bin/sh']:
                    i = tarfile.TarInfo(link)
                    i.type, i.linkname = tarfile.SYMTYPE, '/bin/busybox'
                    t.addfile(i)
        else:
            tarfile.open(empty, 'w').close()
        a = []
        for path, what in files.items():
            if isinstance(what, str):
                f = self.d / ('f-' + path.replace('/', '-'))
                f.write_text(what, newline='\n')
                what = f
            a.append('%s=%s:755' % (path, what))
        subprocess.run([sys.executable, '-I', str(HERE / 'initrd.py'), str(self.d / name), str(base), *a], check=True, stdout=subprocess.DEVNULL)

    def put(self, part, what):
        with open(self.disk, 'r+b') as f:
            f.seek(self.at[part][0])
            if isinstance(what, bytes):
                f.write(what)
                return
            with open(what, 'rb') as g:
                while b := g.read(1 << 20):
                    f.write(b) if b.strip(b'\0') else f.seek(len(b), 1)

    def get(self, part, n):
        with open(self.disk, 'rb') as f:
            f.seek(self.at[part][0])
            return f.read(n)

    def message(self, text):
        self.put(self.letters, text.encode().ljust(32, b'\0'))

    def start(self, until, seconds=240):
        """Starts it as its bootloader would, until one of the words is said or it restarts by itself."""
        if not self.get(self.letters, 32).startswith(b'boot-'):
            return 'FIRE OS'
        self.message('')    # the bootloader forgets it as soon as it has read it
        b = self.get('recovery', 16 << 20)
        ks, _, rs = struct.unpack('<3I', b[8:20])
        ramdisk = b[2048 + (ks + 2047) // 2048 * 2048:][:rs]
        old = b[64:576].split(b'\0')[0] == b'old'
        (self.d / 'rd').write_bytes(ramdisk + bytes(-len(ramdisk) % 4) + (self.d / 'extra').read_bytes())
        qemu = [os.environ.get('QEMU64', 'qemu-system-aarch64'), '-cpu', 'cortex-a57', '-m', '1024'] if self.wide else [os.environ.get('QEMU', 'qemu-system-arm'), '-cpu', 'cortex-a15', '-m', '512']
        cmd = [*qemu, '-M', 'virt', '-smp', '2', '-nographic', '-no-reboot', '-nic', 'none', '-kernel', str(self.kernel / 'vmlinuz'), '-initrd', str(self.d / 'rd'),
               '-append', b[64:576].split(b'\0')[0].decode() + ' console=ttyAMA0 loglevel=7 rdinit=/vm panic=5' + ' vm=' + self.say,
               '-drive', 'if=none,id=d,format=raw,file=' + str(self.disk), '-device', 'virtio-blk-device,drive=d']
        p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, stdin=subprocess.DEVNULL)
        stop = threading.Timer(seconds, p.kill)
        stop.start()
        said = 'IT RESTARTS'
        try:
            for l in p.stdout:
                l = l.decode('utf8', 'replace').rstrip()
                self.log.append(l)
                if os.environ.get('SHOW') or re.search(r'VM |igor|panic|segfault', l):
                    print('   ', l[:300], flush=True)
                w = next((w for w in until if re.search(w, l)), None)
                if w:
                    said = w
                    time.sleep(1)
                    break
            else:
                said = 'IT RESTARTS' if stop.is_alive() else 'NOTHING for %d s' % seconds
                if not stop.is_alive():
                    print('   ', '\n    '.join(['the last it said:', *(l[:200] for l in self.log[-20:])]), flush=True)
        finally:
            stop.cancel()
            p.kill()
            p.wait()
        return said


def expect(what, got, want):
    print('%s: %s' % ('ok' if got == want else 'FAIL', what) + ('' if got == want else ' - %s' % got), flush=True)
    if got != want:
        sys.exit(1)


def move(payload, kernel):
    with tempfile.TemporaryDirectory() as t:
        v = Device(t, payload, kernel)
        v.ready()
        expect('the old system puts Igor in and restarts', v.start(['takeover failed']), 'IT RESTARTS')
        settled = r'VM .*from=/dev/loop\d+ +try= good=a arrived= name=Testing data=firmware,igor,igor-os,lost\+found,wifi,'
        expect('Igor runs, is found good and settles; its settings are there and the old system is gone', v.start([settled], 400), settled)
        expect('it starts again', v.start([r'VM system=\S+ .*try= good=a .*name=Testing']), r'VM system=\S+ .*try= good=a .*name=Testing')


def again(payload, kernel):
    with tempfile.TemporaryDirectory() as t:
        v = Device(t, payload, kernel)
        new = v.d / 'data/igor-app/again'
        shutil.copytree(v.d / 'data/igor-new', new)
        (new / 'version').write_text('99.0.0\n')
        (new / 'os').write_text('1.99.0\n')
        img = v.d / 'new.img'
        img.write_bytes(gzip.decompress((new / 'system.img.gz').read_bytes()))
        for c in [x for f in ('version', 'os') for x in ('rm /igor/' + f, 'write %s /igor/%s' % (new / f, f))]:
            subprocess.run(['debugfs', '-w', '-R', c, str(img)], check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        b = img.read_bytes()
        (new / 'system.img.gz').write_bytes(gzip.compress(b, 1))
        (new / 'system.img.sum').write_text(hashlib.sha256(b).hexdigest() + '\n')
        (new / 'sums').write_text(''.join('%s  %s\n' % (hashlib.sha256(f.read_bytes()).hexdigest(), f.name) for f in sorted(new.iterdir()) if f.name != 'sums'))
        v.ready()
        expect('the old system puts Igor in and restarts', v.start(['takeover failed']), 'IT RESTARTS')
        settled = r'VM .*from=/dev/loop\d+ +try= good=a arrived= '
        expect('Igor settles', v.start([settled], 400), settled)
        v.say = 'AGAIN=1'
        expect('a newer one goes in over the one that runs', v.start(['VM takeover: FAILED'], 300), 'IT RESTARTS')
        v.say = 'no=1'
        runs = r'VM system=99.0.0 .*try= good=b .*name=Testing'
        expect('the newer one runs and is found good, with the settings', v.start([runs], 400), runs)


def broken(payload, kernel):
    with tempfile.TemporaryDirectory() as t:
        v = Device(t, payload, kernel)
        v.say = 'TRIAL=50'
        n = v.d / 'data/igor-new'
        # A system that starts and does nothing.
        s = v.d / 'bad'
        (s / 'igor').mkdir(parents=True)
        (s / 'igor/start').write_text('exit 0\n')
        (s / 'igor/start').chmod(0o755)
        for f in 'version', 'os':
            (s / 'igor' / f).write_text((n / f).read_text())
        subprocess.run(['mke2fs', '-q', '-t', 'ext2', '-L', 'igor-system', '-d', str(s), str(v.d / 'bad.img'), '2M'], check=True)
        b = (v.d / 'bad.img').read_bytes()
        (n / 'system.img.gz').write_bytes(gzip.compress(b))
        (n / 'system.img.sum').write_text(hashlib.sha256(b).hexdigest() + '\n')
        v.sums()
        v.ready()
        before = v.get('recovery', 1 << 20)
        expect('a system that does nothing goes in', v.start(['takeover failed']), 'IT RESTARTS')
        for i in 1, 2:
            expect('it is given up, time %d' % i, v.start(['VM OLD'], 600), 'IT RESTARTS')
        expect('the old start-up system goes back in', v.start(['VM OLD']), 'IT RESTARTS')
        expect('the old system runs, with everything it had', v.start([r'VM OLD SYSTEM is back.*misc,somebody']), r'VM OLD SYSTEM is back.*misc,somebody')
        expect('and its start-up system is as it was', v.get('recovery', 1 << 20) == before, True)


if __name__ == '__main__':
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    what = sys.argv[3] if len(sys.argv) > 3 else 'all'
    for f in move, broken, again:
        if what in (f.__name__, 'all'):
            f(sys.argv[1], sys.argv[2])
    print('all right')
