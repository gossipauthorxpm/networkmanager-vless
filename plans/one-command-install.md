# План: установка в одну команду

> Статус: draft  
> Дата: 2026-07-07

## Проблема

Сейчас полная установка требует нескольких ручных шагов из README:

1. Установить **Xray-Core** отдельно (3 варианта, ручной curl/unzip)
2. `task build` + `sudo ./scripts/install.sh` — только Go-стек
3. Для KDE — отдельно `task install:plasma` (CMake, Qt6, sudo)
4. Создать профиль: `nm-xray-setup --sub ...`
5. Проверить systemd, D-Bus, NM reload вручную

Пользователь ожидает: **одна команда → рабочий VPN-плагин**.

---

## Цель

```bash
# Целевой UX (из git clone или curl)
curl -fsSL https://raw.githubusercontent.com/.../scripts/bootstrap.sh | sudo bash

# или из клонированного репозитория
sudo ./scripts/bootstrap.sh
```

После выполнения:

- xray установлен в фиксированный путь
- Go-бинарники + systemd + D-Bus + NM plugin зарегистрированы
- `nm-xrayd` запущен и отвечает на Ping
- (опционально) plasma-nm-xray установлен
- выводится краткая инструкция «создайте профиль»

---

## Текущее vs целевое

| Аспект | Сейчас | Цель |
|--------|--------|------|
| Точка входа | `install.sh` → `task install` | `bootstrap.sh` — полный цикл |
| Xray | Вручную, вне репозитория | Автоустановка pin-версии |
| Зависимости сборки | task, go — не проверяются | Детект + подсказка/pacman/dnf/apt |
| KDE UI | Отдельный скрипт | Флаг `--plasma` / авто-детект KDE |
| Проверка | Ручная (`busctl`, `nmcli`) | Встроенный `bootstrap verify` |
| Удаление | `task uninstall` (неполный) | `bootstrap.sh --uninstall` |

```mermaid
flowchart LR
    subgraph bootstrap["bootstrap.sh"]
        D1[detect OS]
        D2[install deps]
        D3[xray install]
        D4[go build]
        D5[task install]
        D6[systemd + dbus]
        D7[plasma optional]
        D8[verify]
    end

    D1 --> D2 --> D3 --> D4 --> D5 --> D6 --> D7 --> D8
```

---

## Фаза 0 — Единая точка входа

### `scripts/bootstrap.sh`

```bash
#!/usr/bin/env bash
# Usage:
#   sudo ./scripts/bootstrap.sh [options]
#
# Options:
#   --prefix /usr          installation prefix
#   --plasma               build & install KDE plugin
#   --no-xray              skip xray download (already installed)
#   --xray-version VER     override pin from packaging/xray.version
#   --from-release         install prebuilt binaries instead of building
#   --uninstall            remove all installed components
#   --verify-only          health check without install
```

**Поведение по умолчанию:**

- `--prefix /usr`
- xray: скачать pin-версию (см. [xray-core-integration.md](xray-core-integration.md))
- plasma: пропустить; включить только с `--plasma` или если `DESKTOP_SESSION` содержит `plasma`

**Обёртка над существующим:**

`bootstrap.sh` вызывает `scripts/install.sh` (или `task install`) — не дублирует логику установки файлов.

---

## Фаза 1 — Установка Xray

Переиспользовать задачи из плана xray-core-integration:

| Task | Действие |
|------|----------|
| `task xray:install` | Скачать `packaging/xray.version` → `/usr/lib/nm-xray/xray/current` |
| `task xray:verify` | `xray version` + smoke |

**Интеграция в systemd:**

В `packaging/nm-xrayd.service` задать:

```ini
Environment=NM_XRAYD_XRAY_BINARY=/usr/lib/nm-xray/xray/current
```

**Архитектуры:** `amd64`, `arm64` (детект `uname -m`).

---

## Фаза 2 — Зависимости сборки

### Детект дистрибутива

| ID | Пакеты (build) | Пакеты (runtime) |
|----|----------------|------------------|
| fedora/rhel | `golang`, `task`, `git` | `NetworkManager`, `dbus`, `iproute` |
| debian/ubuntu | `golang-go`, `task` (или бинарник) | то же |
| arch | `go`, `go-task` | то же |
| plasma (доп.) | `cmake`, `extra-cmake-modules`, `qt6-*`, `plasma-framework` | — |

**Стратегия:**

1. Если `go` и `task` есть — собираем из исходников.
2. Если нет — предложить `--from-release` (GitHub Releases, когда появятся артефакты).
3. Если нет прав root — вывести ошибку с понятным текстом.

---

## Фаза 3 — Task-задачи верхнего уровня

Добавить в `Taskfile.yml`:

```yaml
install:all:
  desc: Full install — xray + nm-xray stack
  cmds:
    - task: xray:install
    - task: install
    - task: postinstall

install:all:plasma:
  desc: Full install including KDE UI plugin
  cmds:
    - task: install:all
    - task: install:plasma

postinstall:
  desc: systemd, dbus reload, NM reload, start daemon
  cmds:
    - ./scripts/postinstall.sh

verify:
  desc: Health check after install
  cmds:
    - ./scripts/verify-install.sh
```

`scripts/install.sh` остаётся для обратной совместимости; внутри может делегировать в `bootstrap.sh --skip-deps`.

---

## Фаза 4 — Проверка установки (`verify-install.sh`)

Автоматические проверки:

```bash
# 1. Бинарники
command -v nm-xrayd nm-xray-vpn nm-xray-setup

# 2. Xray
/usr/lib/nm-xray/xray/current version

# 3. systemd
systemctl is-active nm-xrayd

# 4. D-Bus
busctl call org.freedesktop.nm_xrayd /org/freedesktop/nm_xrayd \
  org.freedesktop.nm_xrayd Ping

# 5. NetworkManager plugin
test -f /usr/lib/NetworkManager/VPN/nm-xray-vpn.name

# 6. Plasma (если --plasma)
test -f /usr/lib64/qt6/plugins/plasma/network/vpn/plasmanetworkmanagement_xrayui.so
```

Exit code 0 — всё OK; иначе — конкретная ошибка и hint.

---

## Фаза 5 — Удаление

`bootstrap.sh --uninstall`:

1. `systemctl disable --now nm-xrayd`
2. `task uninstall`
3. Удалить `/usr/lib/nm-xray/` (xray)
4. Удалить plasma plugin (если был установлен)
5. `systemctl reload dbus && nmcli general reload`

---

## Фаза 6 — Установка без git clone (опционально)

Для публикации:

```bash
curl -fsSL https://install.nm-xray.dev | sudo bash
# или
curl -fsSL .../bootstrap.sh | sudo bash -s -- --plasma
```

**Требования:**

- Хостинг `bootstrap.sh` и checksums на GitHub Releases
- Пин версии релиза в URL или флаг `--version v0.x.y`

Отложить до первого стабильного релиза с prebuilt binaries.

---

## Фаза 7 — Пакетные менеджеры (долгосрочно)

| Формат | Файл | Примечание |
|--------|------|------------|
| RPM | `packaging/rpm/nm-xray.spec` | Fedora COPR |
| DEB | `packaging/deb/` | PPA или `.deb` в Releases |
| AUR | `PKGBUILD` | Отдельный репозиторий или subdirectory |

`bootstrap.sh` остаётся fallback для разработчиков и нестандартных систем.

---

## Итоговый UX для пользователя

```bash
# Минимальный путь (после clone)
sudo ./scripts/bootstrap.sh

# KDE Plasma
sudo ./scripts/bootstrap.sh --plasma

# Только проверить
sudo ./scripts/bootstrap.sh --verify-only

# Создать профиль (после bootstrap)
nm-xray-setup --sub 'https://...' --name 'VPND' --node 'Germany'
nmcli connection up 'VPND'
```

---

## Roadmap

| Фаза | Приоритет | Зависимости | Оценка |
|------|-----------|-------------|--------|
| 0. bootstrap.sh skeleton | P0 | — | 0.5 дня |
| 1. xray auto-install | P0 | xray-core-integration фаза 0 | 1 день |
| 2. deps detect | P1 | — | 0.5 дня |
| 3. task install:all | P1 | фазы 0–1 | 0.25 дня |
| 4. verify script | P1 | — | 0.5 дня |
| 5. uninstall | P2 | — | 0.25 дня |
| 6. curl installer | P3 | релиз + артефакты | 1 день |
| 7. RPM/DEB | P3 | стабильный API | 2+ дня |

---

## Связанные планы

- [project-structure.md](project-structure.md) — какие подпрограммы ставит bootstrap
- [xray-core-integration.md](xray-core-integration.md) — `task xray:install`, pin версии
