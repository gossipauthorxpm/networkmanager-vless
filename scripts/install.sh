#!/usr/bin/env bash
set -euo pipefail

PREFIX="${PREFIX:-/usr}"
ROOT="${DESTDIR:-}"

echo "Installing nm-xray (prefix=${PREFIX})"
task install PREFIX="${PREFIX}" DESTDIR="${ROOT}"

if [[ "${ROOT}" == "" ]]; then
  systemctl daemon-reload || true
  systemctl enable nm-xrayd.service || true
  systemctl restart nm-xrayd.service || systemctl start nm-xrayd.service || true
  systemctl reload dbus || true
  nmcli general reload || true
  # NetworkManager keeps nm-xray-vpn running; restart it to load new binary.
  pkill -x nm-xray-vpn 2>/dev/null || true
fi

echo
echo "Installed. Next steps:"
echo "  1) Ensure xray is installed and in PATH for root"
echo "  2) nm-xray-setup --sub '<subscription-url>' --name 'VPND' --node 'Germany'"
echo "  3) nmcli connection up 'VPND'   # or toggle VPN in system settings"
echo
echo "If VPN was already running, nm-xray-vpn was restarted to load the new binary."
