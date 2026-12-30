# Debian 13 with what Neru needs to build. Its old libc lets the result run on newer systems.
# image: https://cloud.debian.org/images/cloud/trixie/latest/debian-13-generic-arm64.qcow2
# image-amd64: https://cloud.debian.org/images/cloud/trixie/latest/debian-13-generic-amd64.qcow2
# parts: linux debian
export DEBIAN_FRONTEND=noninteractive
apt-get install -y -qq git gcc g++ pkg-config libcairo2-dev libwayland-dev libx11-dev libxtst-dev libxrandr-dev libxrender-dev \
  libxext-dev libxfixes-dev libxkbcommon-dev libei-dev liboeffis-dev libfontconfig-dev libpipewire-0.3-dev
curl -fsSL https://go.dev/dl/go1.27.5.linux-$(dpkg --print-architecture).tar.gz | tar -xz -C /usr/local
ln -s /usr/local/go/bin/go /usr/local/bin/go
