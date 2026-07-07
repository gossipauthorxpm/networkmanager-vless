# План интеграции актуального Xray-Core

> Статус: draft  
> Дата: 2026-07-07  
> Целевая версия: Xray-Core v26.x (pin: [v26.6.27](https://github.com/XTLS/Xray-core/releases/tag/v26.6.27))

## Цель

Встроить актуальный **Xray-Core** как управляемый backend приложения, а не внешний бинарник «где-то в PATH».

---

## Текущее состояние vs целевое

| Аспект | Сейчас | Цель |
|--------|--------|------|
| Бинарник | Внешний, `PATH` / `NM_XRAYD_XRAY_BINARY` | Управляемый, с pin версии |
| TUN routing | Ручной `ip rule` в `internal/netmgr` | Гибрид: Xray TUN helpers + fallback |
| Версия | Неизвестна | Видна в `GetStatus`, проверяется при connect |
| Обновление | Вручную | `task xray:update` + reconnect |
| Конфиг | Статичный TUN JSON | Адаптер под capabilities xray |

```mermaid
flowchart TB
    subgraph today["Сейчас"]
        D1[nm-xrayd] --> R1[netmgr ip rule]
        D1 --> X1[xray из PATH]
    end

    subgraph target["Цель"]
        D2[nm-xrayd] --> CM[core.Manager]
        CM --> VP[Version + Capabilities]
        CM --> CG[Config Generator v2]
        CM --> X2["/usr/lib/nm-xray/xray/current"]
        CG -->|autoSystemRoutingTable| X2
        D2 --> RM[RouteManager fallback]
    end
```

---

## Фаза 0 — Политика версий

**Решения:**

1. **Минимальная поддерживаемая версия:** `>= 26.6.0`  
   (Linux TUN auto-routing: [PR #6366](https://github.com/XTLS/Xray-core/pull/6366))
2. **Pin по умолчанию:** `26.6.27` в `packaging/xray.version`
3. **Канал обновлений:** GitHub Releases + `.dgst` checksum
4. **Архитектуры:** `amd64`, `arm64` (расширить позже)

**Файлы:**

```
packaging/
  xray.version           # 26.6.27
  xray.supported.json    # min/max, arch map
```

**Task-задачи:**

| Задача | Назначение |
|--------|------------|
| `task xray:version` | Показать установленную и целевую версию |
| `task xray:install` | Скачать pin-версию |
| `task xray:update` | Обновить до latest stable |
| `task xray:verify` | `xray version` + smoke test |

---

## Фаза 1 — Core Manager

Вынести работу с xray из `internal/core/runner.go` в полноценный слой.

### `internal/core/manager.go`

```go
type Manager struct {
    binaryPath string
    version    Version
    caps       Capabilities
}

type Capabilities struct {
    TunAutoRoute    bool // autoSystemRoutingTable on Linux
    TunAutoOutbound bool // autoOutboundsInterface
    TunFD           bool // XRAY_TUN_FD (опционально, PR #6338)
}
```

### Логика

1. **При старте daemon** — resolve binary, `xray version`, parse semver
2. **При connect** — проверить `version >= minSupported`
3. **При несовместимости** — structured error: `{code: "xray_version_unsupported", message: "..."}`

### Пути установки

```
/usr/lib/nm-xray/
  xray/
    26.6.27/xray
    current -> 26.6.27/xray
  geoip.dat          # опционально, фаза 3
  geosite.dat
```

Дефолт в systemd unit:

```
Environment=NM_XRAYD_XRAY_BINARY=/usr/lib/nm-xray/xray/current
```

---

## Фаза 2 — Config Generator v2

Адаптировать `internal/config/generator.go` под актуальный TUN API:  
[документация TUN](https://xtls.github.io/en/config/inbounds/tun.html)

### Для xray >= 26.6 (Linux)

```json
{
  "inbounds": [{
    "protocol": "tun",
    "settings": {
      "name": "xray0",
      "mtu": 1500,
      "gateway": ["198.18.0.1/15"],
      "autoSystemRoutingTable": ["0.0.0.0/0"],
      "autoOutboundsInterface": "auto"
    }
  }]
}
```

### Стратегия routing

| Режим | Когда | Кто настраивает маршруты |
|-------|-------|--------------------------|
| **native** | xray ≥ 26.6 + caps | Xray (`autoSystemRoutingTable`) |
| **hybrid** | native + split-tunnel | Xray default route + nm-xrayd policy rules |
| **legacy** | xray < 26.6 | Только `netmgr` (текущий код) |

### API

```go
func Generate(p *node.Profile, opts Options, caps Capabilities) (*XrayConfig, error)
```

- VLESS/Reality outbound — без изменений
- bypass server IP в routing rules — оставить всегда (anti-loop)
- DNS — вынести в отдельный preset (фаза 3)

---

## Фаза 3 — Упрощение netmgr

После включения `autoSystemRoutingTable`:

**Убрать из daemon (в режиме native):**

- ручной `ip rule priority 50 → table 1001`
- default route в custom table

**Оставить в daemon:**

- cleanup on disconnect (если xray не откатывает всё)
- split-tunnel rules (если нужны)
- DNS через `systemd-resolved` (xray на Linux system DNS не настраивает)

```mermaid
sequenceDiagram
    participant D as nm-xrayd
    participant X as xray 26.6+
    participant OS as Linux net

    D->>X: config with autoSystemRoutingTable
    X->>OS: TUN + routes + bind outbound iface
    D->>OS: DNS (resolved) optional
    Note over D,OS: netmgr only for DNS/split-tunnel

    D->>X: SIGTERM on disconnect
    D->>OS: DNS rollback
```

---

## Фаза 4 — Установка и обновление в Taskfile

### `task xray:install`

1. Читает `packaging/xray.version`
2. Определяет arch (`uname -m`)
3. Скачивает `Xray-linux-64.zip` с GitHub
4. Проверяет `.dgst`
5. Распаковывает в `/usr/lib/nm-xray/xray/<version>/`
6. Обновляет symlink `current`
7. Пишет `/var/lib/nm-xray/xray.json` (метаданные)

### `task xray:update`

1. Запрашивает latest release (GitHub API)
2. Сравнивает с installed
3. Скачивает, если новее
4. Если VPN активен — предупреждает: нужен reconnect

### Интеграция в `scripts/install.sh`

```bash
task xray:install
task install
```

---

## Фаза 5 — D-Bus / UI статус версии

Расширить `GetStatus`:

```json
{
  "connected": true,
  "xray": {
    "version": "26.6.27",
    "path": "/usr/lib/nm-xray/xray/current",
    "capabilities": ["tun_auto_route"]
  },
  "node_name": "Germany"
}
```

Позже — показ в GTK editor / `nm-xray-setup --status`.

---

## Фаза 6 — Тестирование

### Матрица

| Сценарий | xray | ОС |
|----------|------|-----|
| VLESS Reality + vision | 26.6.27 | Fedora 42 |
| vpnd.io subscription | 26.6.27 | Ubuntu 24.04 |
| Reconnect после update | 26.6.26 → .27 | любой |
| Legacy fallback | < 26.6 (mock) | CI only |
| Disconnect cleanup | 26.6.27 | CI + manual |

### Автотесты

```
internal/core/version_test.go
internal/config/generator_v26_test.go
test/integration/tun_test.go      # skip if no xray/no root
```

### Smoke в CI

```yaml
- task: build
- task: test
- task: xray:install DESTDIR=/tmp/stage
- ./bin/nm-xrayctl gen "vless://..." | jq .
```

---

## Фаза 7 — Будущее: unprivileged xray (опционально)

[PR #6338](https://github.com/XTLS/Xray-core/pull/6338) — `XRAY_TUN_FD`:

```
privileged nm-xrayd:
  1. open /dev/net/tun, configure iface
  2. spawn xray with XRAY_TUN_FD=3 (non-root)
  3. xray only processes packets
```

Плюс: меньше attack surface. Минус: сложнее lifecycle.  
**Не в MVP.** Заложить в `Capabilities.TunFD`.

---

## Roadmap

| # | Milestone | Результат |
|---|-----------|-----------|
| M1 | `packaging/xray.version` + `task xray:install` | Pin-версия в `/usr/lib/nm-xray/` |
| M2 | `core.Manager` + version check | Daemon знает версию xray |
| M3 | Config v2 с `autoSystemRoutingTable` | Меньше ручного routing |
| M4 | `netmgr` hybrid/legacy modes | Без регрессий на старом xray |
| M5 | `task xray:update` + README | Обновление одной командой |
| M6 | `GetStatus` + integration tests | Наблюдаемость и CI |

**Рекомендуемый порядок:** M1 → M2 → M3 → M4 → M5 → M6

---

## Риски

| Риск | Митигация |
|------|-----------|
| Prerelease xray (v26.6.27) | Pin + opt-in `task xray:update --channel=stable` |
| Routing loop при auto-route | `autoOutboundsInterface: "auto"` + bypass server IP |
| Xray не чистит routes при crash | watchdog в daemon + `ExecStopPost` cleanup script |
| Breaking changes в JSON schema | `Capabilities` + version gate |
| geoip/geosite для routing rules | Bundle dat-файлы рядом с xray (фаза 3) |

---

## Минимальный diff по репозиторию

```
internal/core/
  manager.go       # NEW: version, caps, resolve binary
  version.go       # NEW: parse semver from `xray version`
  runner.go        # refactor: use Manager

internal/config/
  generator.go     # extend TunSettings
  tun_v26.go       # NEW: native TUN profile

internal/netmgr/
  routing.go       # add Mode: native|legacy|hybrid

packaging/
  xray.version
  xray.supported.json

Taskfile.yml
  xray:install, xray:update, xray:verify

scripts/install.sh   # + task xray:install
```

---

## Связанные документы

- [README.md](../README.md) — установка и подключение к ОС
- [AGENTS.md](../AGENTS.md) — структура проекта для разработки
