#!/bin/sh
# Build campus-auth .ipk package for OpenWrt
# Usage: ./package.sh [arch]
#   arch: mipsle (default), mips, arm, arm64, amd64
#
# Prerequisites:
#   - Go 1.22+
#   - ar, tar, gzip (pre-installed on Linux)
#
# Output: dist/campus-auth_1.0-1_<arch>.ipk

set -e
ROOT="$(cd "$(dirname "$0")" && pwd)"
ARCH="${1:-mipsle}"
VER="2.0"
REL="1"
NAME="campus-auth"
OUTDIR="$ROOT/dist"
TMPDIR="$OUTDIR/_tmp_${ARCH}"

# --- Determine arch mapping ---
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
echo " Building $NAME $VER-$REL for $ARCH"
echo " PKG_ARCH=$PKG_ARCH"
echo " GOOS=$GOOS GOARCH=$GOARCH ${GOMIPS:+GOMIPS=$GOMIPS} ${GOARM:+GOARM=$GOARM}"
echo "=========================================="

# --- Step 1: Check prerequisites ---
command -v go  >/dev/null 2>&1 || { echo "ERROR: Go not found. Install Go 1.22+ from https://go.dev/dl/"; exit 1; }
command -v ar  >/dev/null 2>&1 || { echo "ERROR: ar not found. Install binutils."; exit 1; }
command -v tar >/dev/null 2>&1 || { echo "ERROR: tar not found."; exit 1; }

rm -rf "$TMPDIR"
mkdir -p "$TMPDIR/data/usr/sbin"
mkdir -p "$TMPDIR/data/etc/config"
mkdir -p "$TMPDIR/data/etc/init.d"
mkdir -p "$TMPDIR/data/etc/uci-defaults"
mkdir -p "$TMPDIR/data/usr/lib/lua/luci/controller"
mkdir -p "$TMPDIR/control"

# --- Step 2: Cross-compile Go binary ---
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

# --- Step 3: Package data ---
echo ""
echo " [2/4] Building data.tar.gz..."

cp "$ROOT/files/etc/config/campus-auth"        "$TMPDIR/data/etc/config/"
cp "$ROOT/files/etc/init.d/campus-auth"        "$TMPDIR/data/etc/init.d/"
cp "$ROOT/files/etc/uci-defaults/campus-auth"  "$TMPDIR/data/etc/uci-defaults/"
cp "$ROOT/luci/controller/campus-auth.lua"     "$TMPDIR/data/usr/lib/lua/luci/controller/"

chmod 755 "$TMPDIR/data/etc/init.d/campus-auth"
chmod 755 "$TMPDIR/data/etc/uci-defaults/campus-auth"

tar czf "$TMPDIR/data.tar.gz" -C "$TMPDIR/data" .
INSTALLED_SIZE=$(du -sk "$TMPDIR/data" | cut -f1)

# --- Step 4: Package control ---
echo ""
echo " [3/4] Building control.tar.gz..."

cat > "$TMPDIR/control/control" <<CTL
Package: $NAME
Version: $VER-$REL
Depends: libc
License: GPL-3.0-or-later
Section: net
Architecture: $PKG_ARCH
Installed-Size: $INSTALLED_SIZE
Maintainer: campus-auth
Source: https://github.com/eridani/campus-auth
Description: Campus network Web Portal auth proxy for OpenWrt.
 Reverse proxy with URL rewriting for captive portal login.
 Supports configurable network interfaces for wired and
 wireless authentication scenarios.
CTL

echo "/etc/config/campus-auth" > "$TMPDIR/control/conffiles"

cat > "$TMPDIR/control/postinst" <<'POST'
#!/bin/sh
[ -z "${IPKG_INSTROOT}" ] || { exit 0; }
/etc/init.d/campus-auth enable 2>/dev/null || true
/etc/init.d/campus-auth start 2>/dev/null || true
exit 0
POST

cat > "$TMPDIR/control/prerm" <<'PRERM'
#!/bin/sh
[ -z "${IPKG_INSTROOT}" ] || { exit 0; }
/etc/init.d/campus-auth stop 2>/dev/null || true
/etc/init.d/campus-auth disable 2>/dev/null || true
exit 0
PRERM

chmod 755 "$TMPDIR/control/postinst" "$TMPDIR/control/prerm"

tar czf "$TMPDIR/control.tar.gz" -C "$TMPDIR/control" .

# --- Step 5: Create .ipk ---
echo ""
echo " [4/4] Assembling .ipk..."

echo "2.0" > "$TMPDIR/debian-binary"

IPK_FILE="$OUTDIR/${NAME}_${VER}-${REL}_${PKG_ARCH}.ipk"
mkdir -p "$OUTDIR"
cd "$TMPDIR"
ar -rcs "$IPK_FILE" debian-binary control.tar.gz data.tar.gz
cd "$ROOT"

echo ""
echo "=========================================="
echo " Package built successfully!"
echo "=========================================="
echo " File:  $IPK_FILE"
echo " Arch:  $PKG_ARCH"
echo " Size:  $(ls -lh "$IPK_FILE" | awk '{print $5}')"
echo " Binary:$BIN_SIZE"
echo "=========================================="
echo ""
echo " Install:"
echo "   scp $IPK_FILE root@192.168.1.1:/tmp/"
echo "   ssh root@192.168.1.1 'opkg install /tmp/$(basename "$IPK_FILE")'"
echo ""

# Cleanup
rm -rf "$TMPDIR"
