# Sourced by a device's build.
# startup <out> [<path>=<file>[:755]]...   the start-up system: a small Linux from Alpine's packages, and our scripts
# systemimage <out> [size in KB]           the system: Igor, and everything it reads
startup() {
  local out=$1 A=armv7; shift; [ "$ARCH" = arm64 ] && A=aarch64
  python3 tools/alpine.py $A "$WORK/linux.tar" busybox busybox-binsh alpine-baselayout-data musl wpa_supplicant e2fsprogs iw iptables iptables-legacy ca-certificates-bundle
  python3 tools/alpine.py $A "$WORK/tools.tar" busybox-static > /dev/null
  GOARCH=$ARCH go build -trimpath -ldflags "-s -w" -o "$WORK/igorstart" ./cmd/igorstart
  { cat chips/$CHIP/device.env; echo "DEVICE=$D"; echo "NAME=\"$(sed -n 's/^name: *//p' devices/$D/device.yaml)\""; echo "RING=\"$(go run ./cmd/igorcheck -ring devices/$D)\""; } > "$WORK/device.env"
  python3 tools/initrd.py "$out" "$WORK/linux.tar" without=sbin/eapol_test without=usr/lib/engines without=usr/lib/ossl-modules without=etc/ssl/ct_log without=usr/lib/libnl-idiag without=usr/lib/libnl-xfrm without=etc/udhcpc \
    without=usr/sbin/xtables-nft without=usr/sbin/iptables without=usr/sbin/ip6tables without=usr/lib/libnftnl without=usr/lib/libmnl without=usr/share/xtables without=usr/share/iptables \
    only=usr/lib/xtables/libxt_standard.so,libxt_state.so,libxt_conntrack.so,libxt_tcp.so,libxt_udp.so,libxt_REDIRECT.so,libxt_NAT.so,libipt_icmp.so,libip6t_icmp6.so \
    init=base/init:755 usr/bin/pick=base/pick:755 usr/bin/settle=base/settle:755 usr/bin/firewall=base/firewall:755 usr/bin/bootset=chips/$CHIP/bootset:755 \
    usr/bin/igorstart="$WORK/igorstart":755 etc/igor/device.env="$WORK/device.env" etc/igor/hooks=chips/$CHIP/hooks "$@"
}
systemimage() { rm -f "$1"; mke2fs -q -t ext2 -b 1024 -I 256 -m 0 -L "${SYSTEM_LABEL:-igor-system}" -O ^64bit,^metadata_csum,^has_journal -E root_owner=0:0 -d "$S" "$1" "${2:-131072}"; }
# payload <out.tar.gz> <initrd> <system.img>   what the installer sends to a device, see base/takeover
payload() {
  local W=$WORK/payload; rm -rf "$WORK/payload"; mkdir "$W"
  cp "$2" "$W/initrd"; gzip -9nc "$3" > "$W/system.img.gz"; sha256sum < "$3" > "$W/system.img.sum"; echo "$VERSION" > "$W/version"; echo "$OS" > "$W/os"
  cp base/takeover chips/$CHIP/bootset "$W/"; [ ! -f chips/$CHIP/chip ] || cp chips/$CHIP/chip "$W/"
  [ ! -f "$OUT/kernel" ] || cp "$OUT/kernel" "$W/"
  cp "$WORK/igorstart" "$WORK/device.env" "$W/"; tar xOf "$WORK/tools.tar" bin/busybox.static > "$W/busybox"; chmod 755 "$W/busybox" "$W/igorstart"
  sed -n -e '/^known_as:/,/^[a-z]/s/.*\(A[0-9A-Z]\{11,\}\).*/\1/p' -e 's/^known_as: *{ *model: *\([^ }]*\).*/\1/p' devices/$D/device.yaml | sort -u > "$W/ids"
  (cd "$W" && sha256sum $(ls | grep -v '^sums$') > sums && tar --owner=0 --group=0 --numeric-owner --sort=name --mtime="@$SOURCE_DATE_EPOCH" -cf - . | gzip -1n > "$1")
}
