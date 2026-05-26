#!/bin/sh
# Build campus-auth .apk package for OpenWrt 25.x (APK format)
# Usage: ./package-apk.sh [arch]
#   arch: mipsle (default), mips, arm, arm64, amd64
#
# Prerequisites: Go 1.22+, tar, gzip
#
# Output: dist/campus-auth_1.0-r1_<arch>.apk

set -e
ROOT="$(cd "$(dirname "$0")" && pwd)"
ARCH="${1:-mipsle}"
VER="3.0"
REL="r1"
NAME="campus-auth"
OUTDIR="$ROOT/dist"
TMPDIR="$OUTDIR/_apk_${ARCH}"

case "$ARCH" in
    mipsle) GOOS=linux; GOARCH=mipsle;  GOMIPS=softfloat;     PKG_ARCH="mipsel_24kc"   ;;
    mips)   GOOS=linux; GOARCH=mips;    GOMIPS=softfloat;     PKG_ARCH="mips_24kc"     ;;
    arm)    GOOS=linux; GOARCH=arm;     GOARM=7;              PKG_ARCH="arm_cortex-a7_neon-vfpv4" ;;
    arm64)  GOOS=linux; GOARCH=arm64;                         PKG_ARCH="aarch64_cortex-a53" ;;
    amd64)  GOOS=linux; GOARCH=amd64;                        PKG_ARCH="x86_64"         ;;
    *)
        echo "Unknown arch: $ARCH. Supported: mipsle, mips, arm, arm64, amd64"
        exit 1
        ;;
esac

echo "=========================================="
echo " Building $NAME $VER-$REL for $ARCH (APK)"
echo " PKG_ARCH=$PKG_ARCH"
echo "=========================================="

command -v go  >/dev/null 2>&1 || { echo "ERROR: Go not found."; exit 1; }
command -v tar >/dev/null 2>&1 || { echo "ERROR: tar not found."; exit 1; }

rm -rf "$TMPDIR"
mkdir -p "$TMPDIR/data/usr/sbin"
mkdir -p "$TMPDIR/data/etc/config"
mkdir -p "$TMPDIR/data/etc/init.d"
mkdir -p "$TMPDIR/data/etc/uci-defaults"
mkdir -p "$TMPDIR/data/usr/lib/lua/luci/controller"
mkdir -p "$TMPDIR/control"

# --- Step 1: Cross-compile Go binary ---
echo ""
echo " [1/4] Cross-compiling Go binary..."

export GOOS GOARCH
[ -n "$GOMIPS" ] && export GOMIPS || unset GOMIPS
[ -n "$GOARM" ]  && export GOARM  || unset GOARM

go build -tags netgo -ldflags="-s -w -extldflags=-static" \
    -o "$TMPDIR/data/usr/sbin/$NAME" "$ROOT"

BIN_SIZE=$(du -sh "$TMPDIR/data/usr/sbin/$NAME" | cut -f1)
echo "       Binary: $BIN_SIZE"

if command -v upx >/dev/null 2>&1; then
    echo "       Compressing with UPX..."
    upx --lzma "$TMPDIR/data/usr/sbin/$NAME" 2>/dev/null || true
    BIN_SIZE=$(du -sh "$TMPDIR/data/usr/sbin/$NAME" | cut -f1)
    echo "       After UPX: $BIN_SIZE"
fi

# --- Step 2: Copy data files ---
echo ""
echo " [2/4] Copying data files..."

cp "$ROOT/files/etc/config/campus-auth"        "$TMPDIR/data/etc/config/"
cp "$ROOT/files/etc/init.d/campus-auth"        "$TMPDIR/data/etc/init.d/"
cp "$ROOT/files/etc/uci-defaults/campus-auth"  "$TMPDIR/data/etc/uci-defaults/"
cp "$ROOT/luci/controller/campus-auth.lua"     "$TMPDIR/data/usr/lib/lua/luci/controller/"

chmod 755 "$TMPDIR/data/etc/init.d/campus-auth"
chmod 755 "$TMPDIR/data/etc/uci-defaults/campus-auth"

# --- Step 3: Create APK metadata files ---
echo ""
echo " [3/4] Creating APK metadata..."

INSTALLED_SIZE=$(du -sk "$TMPDIR/data" | cut -f1)

INSTALLED_SIZE_BYTES=$((INSTALLED_SIZE * 1024))

cat > "$TMPDIR/control/.PKGINFO" <<PKG
pkgname = $NAME
pkgver = $VER-$REL
pkgdesc = Campus network Web Portal auth proxy for OpenWrt
url = https://github.com/eridani/campus-auth
builddate = $(date +%s)
packager = campus-auth
size = $INSTALLED_SIZE_BYTES
arch = $PKG_ARCH
license = GPL-3.0-or-later
PKG

cat > "$TMPDIR/control/.post-install" <<'INST'
#!/bin/sh
# Post-install: enable and start service
if [ -z "${IPKG_INSTROOT}" ]; then
    /etc/init.d/campus-auth enable 2>/dev/null || true
    /etc/init.d/campus-auth start 2>/dev/null || true
fi
exit 0
INST

cat > "$TMPDIR/control/.pre-deinstall" <<'PRERM'
#!/bin/sh
# Pre-remove: stop and disable service
if [ -z "${IPKG_INSTROOT}" ]; then
    /etc/init.d/campus-auth stop 2>/dev/null || true
    /etc/init.d/campus-auth disable 2>/dev/null || true
fi
exit 0
PRERM

chmod 755 "$TMPDIR/control/.post-install" "$TMPDIR/control/.pre-deinstall"

# --- Step 4: Package .apk (Go-based mkapk) ---
echo ""
echo " [4/4] Packaging .apk..."

APK_FILE="$OUTDIR/${NAME}_${VER}-${REL}_${PKG_ARCH}.apk"
mkdir -p "$OUTDIR"

# Build mkapk tool once (HOST arch, NOT target)
GOOS= GOARCH= GOMIPS= GOARM= go build -o "$TMPDIR/mkapk" "$ROOT/tools/mkapk/"

# Create APK: mkapk handles control segment + data tarball properly
"$TMPDIR/mkapk" \
    -o "$APK_FILE" \
    -C "$TMPDIR/data" \
    "$TMPDIR/control/.PKGINFO" \
    "$TMPDIR/control/.post-install" \
    "$TMPDIR/control/.pre-deinstall"

# --- Verify APK ---
echo ""
echo " [Verify] Checking APK format..."
python3 -c "
import gzip, tarfile, io, sys

data = open('$APK_FILE', 'rb').read()

# Find all gzip member boundaries
offsets = []
for i in range(len(data)-1):
    if data[i] == 0x1f and data[i+1] == 0x8b:
        offsets.append(i)

if len(offsets) < 3:
    print('ERROR: expected >=3 gzip members, found', len(offsets))
    sys.exit(1)

# Verify each member
try:
    # Member 0: signature
    sig_data = data[offsets[0]:offsets[1]]
    sig = gzip.decompress(sig_data)
    assert len(sig) == 0, f'signature not empty ({len(sig)} bytes)'
    print(f'  Signature: {len(sig_data)} bytes gzip (OK)')

    # Member 1: control
    ctrl_data = data[offsets[1]:offsets[2]]
    ctrl = gzip.decompress(ctrl_data)
    tf = tarfile.open(fileobj=io.BytesIO(ctrl))
    ctrl_files = tf.getnames()
    assert '.PKGINFO' in ctrl_files, '.PKGINFO not in control section'
    print(f'  Control: {len(ctrl_data)} bytes gzip, {len(ctrl_files)} files (OK)')
    for n in ctrl_files:
        ti = tf.getmember(n)
        print(f'    {n} ({ti.mode:o})')
    tf.close()

    # Member 2: data
    data_raw = data[offsets[2]:]
    d = gzip.decompress(data_raw)
    tf2 = tarfile.open(fileobj=io.BytesIO(d))
    print(f'  Data: {len(data_raw)} bytes gzip, {len(tf2.getnames())} files (OK)')
    tf2.close()

    print('  APK format is VALID')
except Exception as e:
    print(f'  APK format INVALID: {e}')
    sys.exit(1)
" || { echo "APK verification FAILED!"; exit 1; }

echo ""
echo "=========================================="
echo " Package built successfully! (APK v2)"
echo "=========================================="
echo " File:  $APK_FILE"
echo " Arch:  $PKG_ARCH"
echo " Size:  $(ls -lh "$APK_FILE" | awk '{print $5}')"
echo "=========================================="
echo ""
echo " sha256: $(sha256sum "$APK_FILE" | cut -d' ' -f1)"
echo ""
echo " Transfer & Install:"
echo "   scp $APK_FILE root@192.168.1.1:/tmp/"
echo "   ssh root@192.168.1.1 'sha256sum /tmp/$(basename "$APK_FILE")'  # verify checksum"
echo "   ssh root@192.168.1.1 'apk add --allow-untrusted /tmp/$(basename "$APK_FILE")'"
echo ""
echo " Remove:"
echo "   ssh root@192.168.1.1 'apk del campus-auth'"
echo ""

# Cleanup
rm -rf "$TMPDIR"
