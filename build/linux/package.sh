#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
export GOMAXPROCS=6 GOFLAGS=-p=6
version=${1:-0.2.70-dev}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+(-dev)?$ ]]
out=$PWD/build/bin
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$out"
for arch in amd64 arm64; do
  machine=x86_64
  if [[ $arch == arm64 ]]; then machine=aarch64; fi
  CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -tags codexcli -ldflags "-s -w -X main.appVersion=$version" -o "$tmp/helper" .
  script="$out/setup-codex-linux-$arch.sh"
  hash=$(sha256sum "$tmp/helper" | cut -d' ' -f1)
  sed -e "s/@MACHINE@/$machine/g" -e "s/@HASH@/$hash/" build/linux/setup.sh.in > "$script"
  gzip -n -c "$tmp/helper" | base64 >> "$script"
  chmod 755 "$script"
done

[[ $(dpkg --print-architecture) == amd64 ]]
npm --prefix frontend run build
name=ciyuanshen-config-assistant
root="$tmp/pkg"
mkdir -p "$root"/{DEBIAN,usr/bin,usr/share/applications,usr/share/pixmaps}
go build -tags production,webkit2_41 -ldflags "-s -w -X main.appVersion=$version" -o "$root/usr/bin/$name" .
install -m644 build/appicon.png "$root/usr/share/pixmaps/$name.png"
cat > "$root/usr/share/applications/$name.desktop" <<DESKTOP
[Desktop Entry]
Name=词元神一键配置助手
Exec=$name
Icon=$name
Type=Application
Categories=Development;Utility;
Terminal=false
DESKTOP
cat > "$root/DEBIAN/control" <<CONTROL
Package: $name
Version: ${version/-dev/~dev}
Architecture: amd64
Maintainer: CiyuanShen <support@ciyuanshen.top>
Depends: libc6 (>= 2.39), libgtk-3-0t64, libwebkit2gtk-4.1-0, libglib2.0-0t64, libjavascriptcoregtk-4.1-0, libgdk-pixbuf-2.0-0, libsoup-3.0-0, ca-certificates, xdg-utils, fonts-noto-cjk
Suggests: nodejs, npm
Description: CiyuanShen desktop configuration assistant for AI clients
CONTROL
dpkg-deb --root-owner-group --threads-max=6 -Zxz -z3 --build "$root" "$out/$name-linux-amd64.deb"
