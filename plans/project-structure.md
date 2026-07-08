# План: организация и разделение подпрограмм

> Статус: draft  
> Дата: 2026-07-07

## Проблема

Репозиторий содержит несколько независимых программ (daemon, NM plugin, CLI-утилиты, KDE UI), но границы между ними размыты:

| Симптом | Где проявляется |
|---------|-----------------|
| Один плоский `internal/` без явных слоёв | `config`, `netmgr`, `nmvpn`, `service`, `session` — всё на одном уровне |
| NM plugin знает слишком много | `internal/nmvpn/plugin.go` — D-Bus VPN, запуск daemon, auth-dialog, маршруты |
| Дублирование путей подключения | `nm-xrayctl connect` → `session.Orchestrator` напрямую; `nm-xray-vpn` → D-Bus → `service.Daemon` → тот же orchestrator |
| CLI-утилиты не сгруппированы | 3 отдельных бинарника (`setup`, `auth-dialog`, `ctl`) с пересекающейся логикой |
| KDE-плагин «рядом», но не в составе | `plasma-nm-xray/` — отдельная сборка (CMake/Qt), не описан как компонент стека |
| Нет контракта зависимостей | Неясно, что может импортировать `nmvpn`, а что — только daemon |

```mermaid
flowchart TB
    subgraph apps["Подпрограммы (cmd/)"]
        D[nm-xrayd]
        V[nm-xray-vpn]
        S[nm-xray-setup]
        A[nm-xray-auth-dialog]
        C[nm-xrayctl]
        P[plasma-nm-xray.so]
    end

    subgraph mixed["Сейчас: общий internal/"]
        SVC[service]
        ORCH[session]
        VPN[nmvpn]
        CFG[config]
        NET[netmgr]
        DBUS[dbusapi / client / server]
        SUB[subscription / parse / node]
    end

    D --> SVC --> ORCH
    V --> VPN --> DBUS
    VPN --> CFG
    VPN --> NET
    C --> ORCH
    S --> DBUS
    P -.->|D-Bus NM| V
```

---

## Цель

Чётко выделить **подпрограммы** (исполняемые компоненты) и **библиотечные слои** (переиспользуемая логика) с односторонними зависимостями.

Принцип: `cmd/*` — тонкие entrypoint'ы; бизнес-логика — в именованных пакетах; интеграции (NM, D-Bus, systemd) — на краях.

---

## Карта подпрограмм

| Подпрограмма | Тип | Запуск | Зависимости |
|--------------|-----|--------|-------------|
| `nm-xrayd` | long-running daemon | systemd | xray, D-Bus system, CAP_NET_ADMIN |
| `nm-xray-vpn` | NM VPN plugin | NetworkManager | D-Bus, `nm-xrayd` |
| `nm-xray-setup` | CLI (admin) | пользователь | D-Bus, `nmcli` |
| `nm-xray-auth-dialog` | CLI (UI) | `nm-xray-vpn` | zenity, D-Bus |
| `nm-xrayctl` | CLI (debug) | разработчик | xray (опционально без daemon) |
| `plasma-nm-xray` | KDE UI plugin | Plasma | Qt6, NM VPN API |

**Группы:**

1. **Runtime** — `nm-xrayd`, `nm-xray-vpn` (production path)
2. **User tools** — `nm-xray-setup`, `nm-xray-auth-dialog`
3. **Developer tools** — `nm-xrayctl`
4. **Desktop integration** — `plasma-nm-xray` (опционально, только KDE)

---

## Целевая структура `internal/`

```
internal/
├── domain/              # чистая предметная область (без OS/D-Bus)
│   ├── node/
│   ├── parse/
│   └── subscription/
│
├── core/                # управление xray-процессом
│   ├── runner.go
│   └── manager.go       # из плана xray-core-integration
│
├── session/             # lifecycle VPN-сессии (orchestrator)
│   └── orchestrator.go
│
├── net/                 # OS networking (было netmgr)
│   └── routing.go
│
├── config/              # генерация JSON для xray
│   └── generator.go
│
├── store/               # персистентность подписок
│
├── daemon/              # application service для nm-xrayd
│   └── service.go       # было internal/service
│
├── dbus/                # единый D-Bus слой
│   ├── api/             # константы, типы (было dbusapi)
│   ├── server/          # экспорт daemon (было dbusserver)
│   └── client/          # клиент для plugin/CLI (было dbusclient)
│
├── nmvpn/               # только NM VPN.Plugin (тонкий адаптер)
│   └── plugin.go
│
└── cli/                 # общие флаги/хелперы для cmd/* (по необходимости)
```

### Правила зависимостей

```
domain  ←  config, core, session, store
core    ←  session
session ←  daemon
net     ←  session, nmvpn (только emit IP config)
dbus/*  ←  daemon, nmvpn, cmd/*
nmvpn   ←  dbus/client, dbus/api  (НЕ config, НЕ net напрямую)
cmd/*   ←  один пакет приложения + dbus/client (для CLI)
```

Запрещено: `domain` → что-либо кроме stdlib; `nmvpn` → `session` / `core`.

---

## Фаза 1 — Документация и границы (без большого рефакторинга)

**Задачи:**

1. Добавить `docs/architecture.md` — диаграмма подпрограмм и data flow (Connect).
2. В `AGENTS.md` — таблица подпрограмм + «кто кого вызывает».
3. В каждом `cmd/*/main.go` — комментарий: роль, bus, зависимости.
4. Зафиксировать import-lint правило (опционально `go-arch-lint` или `depguard` в CI).

**Критерий готовности:** новый разработчик понимает, куда класть код, не читая весь `internal/`.

---

## Фаза 2 — Консолидация D-Bus

**Задачи:**

1. Переименовать `internal/dbusapi` → `internal/dbus/api`.
2. Переименовать `internal/dbusserver` → `internal/dbus/server`.
3. Переименовать `internal/dbusclient` → `internal/dbus/client`.
4. Единый `internal/dbus/doc.go` с описанием контракта (методы daemon, сигналы VPN).

**Критерий готовности:** все D-Bus-импорты идут из `internal/dbus/...`.

---

## Фаза 3 — Разгрузка `nmvpn`

Сейчас plugin делает слишком много. Вынести:

| Логика | Куда |
|--------|------|
| `runAuthDialog`, `tryStartDaemon` | `internal/nmvpn/lifecycle.go` или `internal/cli/dialog.go` |
| `emitConfig`, IP/routes | `internal/nmvpn/ipconfig.go` (тонкая обёртка над `net/`) |
| Connect → daemon | только `dbus/client.Connect()` |

Plugin остаётся адаптером NM ↔ D-Bus, без прямого импорта `config`.

**Критерий готовности:** `nmvpn` не импортирует `config`; маршруты — через `net/`.

---

## Фаза 4 — Унификация CLI

Варианты (выбрать один):

| Вариант | Плюсы | Минусы |
|---------|-------|--------|
| **A. Оставить 3 бинарника** | Совместимость с NM/packaging | Дублирование entrypoint'ов |
| **B. `nm-xray` с subcommands** | Один бинарник в PATH | Нужны symlink'и для NM (`nm-xray-auth-dialog`) |
| **C. Гибрид** | `nm-xray` + thin wrappers | Два способа вызова |

**Рекомендация:** вариант C — `nm-xray setup|dialog|ctl`, старые имена — symlink в `packaging/`.

---

## Фаза 5 — `plasma-nm-xray` как отдельный компонент

**Задачи:**

1. `plasma-nm-xray/README.md` — зависимости, сборка, установка.
2. В корневом README — явная пометка «optional component».
3. `task build:plasma` / `task install:plasma` остаются, но входят в общий `task install:all` (см. план установки).
4. Версионирование: тегировать вместе с Go-стеком или отдельно — зафиксировать в RELEASE.md.

---

## Фаза 6 — Переименование `service` → `daemon`

Минимальный diff для ясности:

- `internal/service` → `internal/daemon`
- `service.Daemon` → `daemon.Service` (или оставить `Daemon`)

---

## Не делать (scope control)

- Разбивать на несколько Go-модулей (`go.work`) — преждевременно для размера проекта.
- Выносить `plasma-nm-xray` в отдельный репозиторий — пока тесная связь с NM plugin.
- Microservices / отдельные процессы кроме уже существующих.

---

## Roadmap

| Фаза | Приоритет | Оценка |
|------|-----------|--------|
| 1. Документация границ | P0 | 0.5 дня |
| 2. D-Bus консолидация | P1 | 0.5 дня |
| 3. Разгрузка nmvpn | P1 | 1 день |
| 4. CLI унификация | P2 | 1 день |
| 5. plasma как компонент | P2 | 0.5 дня |
| 6. service → daemon | P3 | 0.25 дня |

---

## Связанные планы

- [one-command-install.md](one-command-install.md) — установка всех подпрограмм одной командой
- [xray-core-integration.md](xray-core-integration.md) — слой `internal/core/manager`
