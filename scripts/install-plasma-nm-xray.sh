#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUILD="${ROOT}/.cache/plasma-nm-xray-build"
PLUGIN_NAME="plasmanetworkmanagement_xrayui.so"

# Fedora/RHEL Qt plugin dir used by Plasma (qtpaths6 --plugin-dir).
PLUGIN_DIR="${PLUGIN_DIR:-/usr/lib64/qt6/plugins/plasma/network/vpn}"

"${ROOT}/scripts/build-plasma-nm-xray.sh"

if [[ -f "${BUILD}/${PLUGIN_NAME}" ]]; then
  sudo install -d "${PLUGIN_DIR}"
  sudo install -m 0755 "${BUILD}/${PLUGIN_NAME}" "${PLUGIN_DIR}/${PLUGIN_NAME}"
else
  sudo cmake --install "${BUILD}"
  if [[ ! -f "${PLUGIN_DIR}/${PLUGIN_NAME}" ]]; then
    echo "error: ${PLUGIN_DIR}/${PLUGIN_NAME} not found after install" >&2
    echo "check: sudo find /usr -name '${PLUGIN_NAME}'" >&2
    exit 1
  fi
fi

# Remove wrong install path from default /usr/local prefix, if present.
sudo rm -f "/usr/local/lib64/qt6/plugins/plasma/network/vpn/${PLUGIN_NAME}" 2>/dev/null || true

echo
echo "Installed: ${PLUGIN_DIR}/${PLUGIN_NAME}"
echo "Reload KDE session (log out/in) before connecting VPN from Plasma."
