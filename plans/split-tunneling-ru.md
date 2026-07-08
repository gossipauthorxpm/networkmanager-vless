# План: раздельное туннелирование по модели v2rayN (RU)

> Статус: draft  
> Дата: 2026-07-08  
> Источник: [v2rayN](https://github.com/2dust/v2rayN) RU regional preset + [runetfreedom](https://github.com/runetfreedom)

## Цель

Реализовать три режима маршрутизации трафика по образцу v2rayN для региона Россия:

1. **Блеклист → прокси** — через VPN только заблокированные в РФ ресурсы
2. **Вайтлист мимо прокси** — (кастомный режим, в RU-пресете v2rayN отсутствует)
3. **Всё кроме РФ → прокси** — российский трафик напрямую, остальное через VPN

Дополнительно: полный туннель (`all`) как четвёртый режим.

---

## Что делает v2rayN (и что копируем)

v2rayN **не содержит** логику split tunnel в коде — она вынесена во внешние репозитории:

| Репозиторий | Назначение |
|---|---|
| [russia-v2ray-custom-routing-list](https://github.com/runetfreedom/russia-v2ray-custom-routing-list) | JSON-наборы правил маршрутизации (3 режима) |
| [russia-v2ray-rules-dat](https://github.com/runetfreedom/russia-v2ray-rules-dat) | `geoip.dat` + `geosite.dat` с RU-тегами |

Индекс режимов — `v2rayN/template.json` (версия `RUv1`):

```json
{
  "version": "RUv1",
  "routingItems": [
    { "remarks": "Всё",           "url": ".../all.json" },
    { "remarks": "Всё, кроме РФ", "domainStrategy": "IPOnDemand", "url": ".../all_except_ru.json" },
    { "remarks": "Заблокированное", "domainStrategy": "IPOnDemand", "url": ".../only_blocked.json" }
  ]
}
```

### Соответствие режимам

| Режим | v2rayN | Файл правил | Catch-all |
|---|---|---|---|
| Полный туннель | `RUv1-Всё` | `all.json` | `proxy` |
| Всё кроме РФ → прокси | `RUv1-Всё, кроме РФ` | `all_except_ru.json` | `proxy` |
| Блеклист → прокси | `RUv1-Заблокированное` | `only_blocked.json` | `direct` |
| Whitelist мимо прокси | *нет в RU-пресете* | кастом | `proxy` |

**Важно:** классический whitelist («эти домены напрямую, всё остальное в VPN») в RU-пресете v2rayN **отсутствует**. Ближайший аналог — режим «Заблокированное»: в VPN идёт только blacklist РКН, остальное — direct.

### Внешние URL (как в v2rayN `Global.cs`)

```
Geo:   https://github.com/runetfreedom/russia-v2ray-rules-dat/releases/latest/download/{geoip|geosite}.dat
Rules: https://raw.githubusercontent.com/runetfreedom/russia-v2ray-custom-routing-list/main/v2rayN/template.json
```

### Ключевые geo-теги

| Тег | Источник | Используется в |
|---|---|---|
| `geoip:ru-blocked`, `geosite:ru-blocked` | antifilter + re:filter | `only_blocked` |
| `geoip:ru`, `geosite:ru-available-only-inside` | Loyalsoldier + RU-категории | `all_except_ru` |
| `geoip:private`, `geosite:private` | стандартные | все режимы |
| `geosite:category-ads-all` | AdGuard + Peter Lowe | все режимы (block) |

---

## Текущее состояние проекта

```mermaid
flowchart TB
    subgraph os_layer["Уровень ОС netmgr"]
        RULE["ip rule - table 1001"]
        TUN["default - xray0"]
        BYP["bypass LAN, DNS, сервер"]
    end
    subgraph xray_layer["Уровень Xray generator"]
        SR["bypass сервера - direct"]
        PR["geoip private - direct"]
        IMPL["остальное - proxy"]
    end
    RULE --> TUN
    TUN --> SR
```

Сейчас: **full-tunnel на уровне ядра** + минимальные правила в Xray (`internal/config/generator.go`):

- bypass IP сервера → `direct`
- `geoip:private` → `direct`
- catch-all → `proxy` (неявно, через порядок outbounds)

Нет geo-файлов, нет выбора режима. Профиль NM хранит только `subscription-url` и выбранный узел.

При TUN весь трафик попадает в Xray, split tunnel реализуется **правилами routing внутри Xray** (как в v2rayN). Менять `netmgr` на первом этапе не обязательно.

---

## Целевая архитектура

```mermaid
flowchart TB
    UI["Plasma NM / nm-xray-setup"]
    PROF["NM VPN profile routing-mode"]
    DAEMON["nm-xrayd"]
    RS["internal/routing загрузка и кэш"]
    GEO["geoip.dat + geosite.dat"]
    GEN["config.Generate + routing rules"]
    XRAY["xray TUN"]

    UI --> PROF
    PROF --> DAEMON
    DAEMON --> RS
    RS --> GEO
    RS --> GEN
    GEN --> XRAY
```

### Принцип

1. **ОС** — по-прежнему full-tunnel в TUN (anti-loop bypass остаётся в `internal/netmgr/routing.go`).
2. **Xray routing** — применяет набор правил из runetfreedom.
3. **Geo-файлы** — скачиваются/кэшируются рядом с xray, Xray находит их через `XRAY_LOCATION_ASSET` или `-confdir`.

---

## Логика правил по режимам

Правила обрабатываются **сверху вниз**, первое совпадение побеждает.

### `only_blocked` — блеклист в прокси

| # | Условие | Outbound |
|---|---|---|
| 1 | `protocol: bittorrent` | direct |
| 2 | `geosite:category-ads-all` | block |
| 3 | `geoip:private` | direct |
| 4 | `geosite:private` | direct |
| 5 | IP `1.0.0.1, 1.1.1.1, 8.8.8.8, 8.8.4.4` | proxy |
| 6 | `udp` ports `50000-65535` | proxy (Discord voice) |
| 7 | `geoip:ru-blocked` | proxy |
| 8 | `geosite:ru-blocked` | proxy |
| 9 | catch-all `0-65535` | **direct** |

### `all_except_ru` — всё кроме РФ в прокси

| # | Условие | Outbound |
|---|---|---|
| 1 | `protocol: bittorrent` | direct |
| 2 | `geosite:category-ads-all` | block |
| 3 | `geoip:private`, `geosite:private` | direct |
| 4 | `geoip:ru` + `geosite:ru-available-only-inside` | direct |
| 5 | catch-all | **proxy** |

`domainStrategy: IPOnDemand` — чтобы при совпадении IP-правила домен резолвился до маршрутизации.

### `all` — полный туннель

| # | Условие | Outbound |
|---|---|---|
| 1 | `geosite:category-ads-all` | block |
| 2 | `geoip:private`, `geosite:private` | direct |
| 3 | catch-all | **proxy** |

---

## Фазы реализации

### Фаза 0 — Контракты и типы

**Новый пакет `internal/routing/`:**

```
internal/routing/
  preset.go       # константы режимов, URL источников
  template.go     # парсинг template.json
  ruleset.go      # парсинг all.json / only_blocked.json / all_except_ru.json
  converter.go    # v2rayN RulesItem → config.RoutingRule
  geo.go          # пути, проверка наличия, версия
  updater.go      # скачивание geo + rules (с TTL-кэшем)
```

**Режимы:**

```go
type Mode string

const (
    ModeFullTunnel  Mode = "all"
    ModeExceptRU    Mode = "all_except_ru"
    ModeBlockedOnly Mode = "only_blocked"
    ModeWhitelist   Mode = "whitelist"  // кастом, фаза 5
)
```

**Расширить `config.RoutingRule`** — добавить поля `Protocol`, `Port`, `Network` (есть в JSON runetfreedom, нет в текущей структуре).

**Расширить `config.Options`:**

```go
type Options struct {
    // ...existing...
    RoutingMode    routing.Mode
    DomainStrategy string
    CustomRules    []RoutingRule  // для whitelist
}
```

---

### Фаза 1 — Geo-файлы

**Источник:**  
`https://github.com/runetfreedom/russia-v2ray-rules-dat/releases/latest/download/{geoip,geosite}.dat`

**Пути установки:**

```
/usr/share/nm-xray/geo/
  geoip.dat
  geosite.dat
  .version
```

| Задача | Детали |
|---|---|
| `internal/routing/updater.go` | HTTP GET + atomic rename, checksum |
| `scripts/install.sh` | Скачать geo при установке |
| `task geo:update` | Ручное обновление |
| Env `XRAY_LOCATION_ASSET` | Указать daemon при запуске xray |
| TTL | Обновлять раз в 6–24 ч или по запросу |

---

### Фаза 2 — Импорт правил runetfreedom

**Конвертация** (по образцу v2rayN `V2rayRoutingService`):

1. Скачать `template.json` → выбрать URL по `RoutingMode`.
2. Скачать JSON правил (или `//go:embed` как offline fallback).
3. Отфильтровать `enabled: false`.
4. Префиксировать anti-loop правила (bypass сервера) **перед** импортированными.
5. Маппинг outbound: `proxy` → `"proxy"`, `direct` → `"direct"`, `block` → `"block"`.
6. Установить `domainStrategy` из template item.

**Тесты:** golden-file — JSON runetfreedom → ожидаемый `XrayConfig.Routing`.

---

### Фаза 3 — DNS по модели v2rayN

v2rayN для RU:

- **Local DNS:** `77.88.8.8` (Yandex) — для direct-трафика
- **Remote DNS:** `8.8.8.8`, DoH `https://dns.google/dns-query` — через proxy

Шаблоны: [russia-v2ray-custom-routing-list/v2rayN/v2ray.json](https://github.com/runetfreedom/russia-v2ray-custom-routing-list/tree/main/v2rayN).

Заменить жёсткий список `1.1.1.1`, `8.8.8.8` в `generator.go` на split-DNS.

---

### Фаза 4 — Хранение режима в профиле NM

**Новый ключ профиля:**

```
routing-mode=all_except_ru   # all | all_except_ru | only_blocked | whitelist
```

| Файл | Изменение |
|---|---|
| `internal/dbusapi/const.go` | `KeyRoutingMode` |
| `internal/nmvpn/plugin.go` | Читать/писать ключ |
| `internal/service/daemon.go` | Передавать в `config.Options` |
| `plasma-nm-xray/xraywidget.cpp` | ComboBox с режимами |
| `cmd/nm-xray-setup` | Флаг `--routing-mode` |

Дефолт: `only_blocked` или `all_except_ru`.

---

### Фаза 5 — Whitelist (опционально)

В v2rayN RU-пресете whitelist нет. Варианты:

**A.** Инверсия `only_blocked` — не подходит.

**B.** Фиксированный `whitelist.json`:

```json
[
  { "domain": ["geosite:ru-available-only-inside"], "ip": ["geoip:ru"], "outboundTag": "direct" },
  { "port": "0-65535", "outboundTag": "proxy" }
]
```

**C.** Пользовательский список — ключ `routing-whitelist=domain1.com,domain2.com` в профиле.

Рекомендация: начать с **B**, потом **C**.

---

### Фаза 6 — UI и UX

**Plasma widget:**

- Выпадающий список режимов
- Статус geo: дата обновления, кнопка «Обновить списки»

**nm-xrayctl:**

```bash
nm-xrayctl routing-modes
nm-xrayctl geo-update
nm-xrayctl geo-status
```

---

## Что не трогаем на первом этапе

| Компонент | Почему |
|---|---|
| `netmgr/routing.go` | Full-tunnel в TUN + split в Xray — рабочая схема v2rayN |
| `autoSystemRoutingTable` | Отдельная фаза из `xray-core-integration.md` |
| sing-box / `.srs` | Проект на Xray, `.dat` достаточно |
| Per-app split | Нет в v2rayN, сложнее на Linux |

---

## Риски и митигация

| Риск | Митигация |
|---|---|
| Geo-файлы устарели | Периодическое обновление + `task geo:update` |
| `geoip:ru` не покрывает `.ru` с зарубежным IP | `IPOnDemand` + `geosite:ru-available-only-inside` |
| Большие dat-файлы | Кэш, обновление по etag, не при каждом connect |
| Нет сети при connect | Embedded fallback rules + локальный geo |
| DNS leak в `only_blocked` | Split-DNS (фаза 3) |

---

## Roadmap

```mermaid
gantt
    title Split tunneling roadmap
    dateFormat YYYY-MM-DD
    section Core
        Фаза 0 типы и контракты     :f0, 2026-07-09, 2d
        Фаза 1 geo файлы             :f1, after f0, 2d
        Фаза 2 импорт правил         :f2, after f1, 3d
    section Integration
        Фаза 3 DNS                   :f3, after f2, 1d
        Фаза 4 NM profile            :f4, after f3, 2d
    section Optional
        Фаза 5 whitelist             :f5, after f4, 3d
        Фаза 6 UI                    :f6, after f4, 2d
```

**MVP:** фазы 0 + 1 + 2 + 4 с режимом `only_blocked` — тест через `nm-xrayctl --routing-mode only_blocked` без UI.

**Первый шаг:**

1. Расширить `RoutingRule` и добавить `internal/routing/converter.go` с тестом на `only_blocked.json`.
2. В `config.Generate` подключить `opts.RoutingMode`.
3. Положить geo из runetfreedom, проверить: `youtube.com` → proxy, `yandex.ru` → direct в режиме `only_blocked`.

---

## Связанные планы

- [xray-core-integration.md](xray-core-integration.md) — geo bundle, hybrid routing, `autoSystemRoutingTable`
- [project-structure.md](project-structure.md) — размещение нового пакета `internal/routing/`
