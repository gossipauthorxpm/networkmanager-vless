# networkmanager-vless

Go helper stack for NetworkManager + Xray-Core (VLESS/TUN).

## Build

```bash
task build test
# or
task check
```

## Install (production)

```bash
sudo ./scripts/install.sh
```

Requires `xray` on PATH for root.

## Layout

- `cmd/nm-xrayd` — system daemon (D-Bus + xray + routing)
- `cmd/nm-xray-vpn` — NetworkManager VPN plugin service
- `cmd/nm-xray-setup` — create NM VPN profile from subscription
- `cmd/nm-xray-auth-dialog` — zenity node picker
- `cmd/nm-xrayctl` — debug CLI

## Dev

```bash
task build
./scripts/dev-daemon.sh
busctl --session call org.freedesktop.nm_xrayd /org/freedesktop/nm_xrayd org.freedesktop.nm_xrayd Ping
```
