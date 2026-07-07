#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CACHE="${ROOT}/.cache"
BUILD="${ROOT}/.cache/plasma-nm-xray-build"
PLASMA_NM_VERSION="${PLASMA_NM_VERSION:-6.6.4}"

need_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Missing command: $1" >&2
    return 1
  fi
}

need_cmd cmake
need_cmd curl
need_cmd tar

if ! test -f /usr/lib64/cmake/KF6NetworkManagerQt/KF6NetworkManagerQtConfig.cmake; then
  cat >&2 <<'EOF'
Build dependencies missing. On Fedora/RHEL install:

  sudo dnf install cmake gcc-c++ qt6-qtbase-devel \
    kf6-kcoreaddons-devel kf6-ki18n-devel kf6-kwidgetsaddons-devel \
    kf6-networkmanager-qt-devel

EOF
  exit 1
fi

if [[ ! -f "${CACHE}/libs/editor/vpnuiplugin.h" ]]; then
  echo "Fetching plasma-nm ${PLASMA_NM_VERSION} headers..."
  mkdir -p "${ROOT}/.cache"
  curl -fsSL "https://invent.kde.org/plasma/plasma-nm/-/archive/v${PLASMA_NM_VERSION}/plasma-nm-v${PLASMA_NM_VERSION}.tar.gz" \
    | tar -xzf - -C "${ROOT}/.cache" --strip-components=1 "plasma-nm-v${PLASMA_NM_VERSION}"
fi

cmake -S "${ROOT}/plasma-nm-xray" -B "${BUILD}" \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX=/usr \
  -DPLASMA_NM_SOURCE_DIR="${CACHE}"

cmake --build "${BUILD}" -j"$(nproc)"

echo
echo "Build complete. Install with:"
echo "  sudo cmake --install ${BUILD}"
echo
echo "Plugin will be installed to:"
echo "  /usr/lib64/qt6/plugins/plasma/network/vpn/plasmanetworkmanagement_xrayui.so"
