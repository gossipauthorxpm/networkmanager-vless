# nm-xray — VLESS VPN через NetworkManager и Xray-Core

Плагин для Linux, который подключает **VLESS-подписку** через **Xray-Core (TUN)** и управляется из стандартных настроек сети (GNOME/KDE/`nmcli`).

NetworkManager отвечает только за lifecycle VPN-профиля. Транспорт, TUN и маршрутизацию выполняет helper-daemon `nm-xrayd`.

---

## Поддерживаемые системы

| Дистрибутив | Статус |
|-------------|--------|
| Fedora / RHEL / CentOS Stream / Rocky / Alma | Поддерживается |
| Debian / Ubuntu / Linux Mint | Поддерживается |
| Arch / Manjaro | Поддерживается (ручная установка) |

**Требования:**

- Linux с **NetworkManager** (`systemctl is-active NetworkManager`)
- `root` или `CAP_NET_ADMIN` для VPN-сессии
- [Task](https://taskfile.dev) (`go-task`) — для сборки
- Go 1.22+ — для сборки из исходников
- **Xray-Core** — отдельный бинарник `xray`
- `nmcli` — создание профиля и подключение
- `zenity` — опционально, выбор узла в диалоге (GNOME / `nm-xray-auth-dialog`)

**Для KDE Plasma** дополнительно нужен UI-плагин `plasma-nm-xray` (см. раздел 3). Без него NetworkManager-плагин работает, но кнопка **Подключить** в Plasma выдаст ошибку *«Plasma is missing support for 'xray' VPN connections»*.

---

## Архитектура (кратко)

```
Настройки сети / nmcli
        ↓
  [KDE] plasma-nm-xray UI plugin  ← только для Plasma (Connect / редактор)
        ↓
NetworkManager  →  nm-xray-vpn (VPN plugin)
        ↓ D-Bus
     nm-xrayd  →  xray run -c config.json  →  TUN xray0
                →  ip rule / routes
```

| Слой | Компонент | Назначение |
|------|-----------|------------|
| NM backend | `nm-xray-vpn` | D-Bus VPN plugin, запускается NetworkManager |
| Daemon | `nm-xrayd` | xray, маршрутизация, кэш подписок |
| KDE UI | `plasmanetworkmanagement_xrayui.so` | Регистрация типа VPN в Plasma, редактор профиля |

GNOME и `nmcli` используют только NM backend. KDE Plasma требует оба слоя.

---

## 1. Установка Xray-Core

Плагин **не включает** xray. Установите бинарник отдельно.

### Вариант A — скачать релиз

```bash
# Пример для amd64 (проверьте актуальный релиз на GitHub)
XRAY_VERSION="25.6.8"
curl -L "https://github.com/XTLS/Xray-core/releases/download/v${XRAY_VERSION}/Xray-linux-64.zip" -o /tmp/xray.zip
sudo unzip -o /tmp/xray.zip -d /usr/local/bin/
sudo chmod +x /usr/local/bin/xray
xray version
```

### Вариант B — в PATH для root

Убедитесь, что `xray` доступен при запуске от root (systemd-сервис `nm-xrayd`):

```bash
sudo which xray
sudo xray version
```

### Вариант C — фиксированный путь (рекомендуется)

```bash
sudo mkdir -p /usr/libexec/xray
sudo cp /path/to/xray /usr/libexec/xray/xray
sudo chmod +x /usr/libexec/xray/xray
```

После установки плагина укажите путь в systemd (см. раздел «Настройка пути к xray»).

---

## 2. Сборка и установка NM-плагина

### Быстрая установка

```bash
git clone <URL-репозитория> networkmanager-vless
cd networkmanager-vless

task build
sudo ./scripts/install.sh
```

Скрипт `install.sh` выполняет:

- установку бинарников в `/usr/libexec` и `/usr/bin`
- регистрацию D-Bus policy
- регистрацию VPN plugin в NetworkManager (`nm-xray-vpn.name`)
- включение и запуск `nm-xrayd.service`

### Ручная установка

```bash
task build
sudo task install
sudo systemctl daemon-reload
sudo systemctl enable --now nm-xrayd
sudo systemctl reload dbus
nmcli general reload
```

### Проверка установки

```bash
# daemon отвечает
busctl call org.freedesktop.nm_xrayd /org/freedesktop/nm_xrayd \
  org.freedesktop.nm_xrayd Ping
# ожидается: s "pong"

sudo systemctl status nm-xrayd

# VPN-тип зарегистрирован в NM
ls /usr/lib/NetworkManager/VPN/nm-xray-vpn.name
```

---

## 3. Установка UI-плагина для KDE Plasma

KDE Plasma **не использует** NM-плагин напрямую. Для кнопки **Подключить** в настройках сети нужен отдельный UI-модуль `plasmanetworkmanagement_xrayui.so` — каталог `plasma-nm-xray/` в этом репозитории.

Без него в логах будет:

```text
org.kde.plasma.nm.libs: VPN "org.freedesktop.NetworkManager.xray" not found, skipping
```

### Зависимости для сборки

**Fedora / RHEL / EPEL:**

```bash
sudo dnf install cmake gcc-c++ qt6-qtbase-devel \
  kf6-kcoreaddons-devel kf6-ki18n-devel kf6-kwidgetsaddons-devel \
  kf6-networkmanager-qt-devel
```

**Debian / Ubuntu:**

```bash
sudo apt install cmake g++ qt6-base-dev \
  libkf6coreaddons-dev libkf6i18n-dev libkf6widgetsaddons-dev \
  libkf6networkmanagerqt-dev
```

Runtime: пакет `plasma-nm` (обычно уже установлен в KDE).

### Установка (рекомендуется)

```bash
cd networkmanager-vless

# Собирает и копирует .so в каталог Plasma
sudo ./scripts/install-plasma-nm-xray.sh

# или через Task
task install:plasma
```

Скрипт ставит плагин в:

```text
/usr/lib64/qt6/plugins/plasma/network/vpn/plasmanetworkmanagement_xrayui.so
```

> **Важно:** `cmake --install` без `-DCMAKE_INSTALL_PREFIX=/usr` может положить файл в `/usr/local/lib64/...` — Plasma **не увидит** его там. Используйте `install-plasma-nm-xray.sh` или проверяйте путь вручную:

```bash
qtpaths6 --plugin-dir
# ожидается: /usr/lib64/qt6/plugins
```

### Ручная установка

```bash
task build:plasma
sudo install -m 0755 \
  .cache/plasma-nm-xray-build/plasmanetworkmanagement_xrayui.so \
  /usr/lib64/qt6/plugins/plasma/network/vpn/
```

### После установки

Перелогиньтесь в сессию KDE (надёжнее, чем `kquitapp6 plasmashell`).

### Проверка

```bash
ls -la /usr/lib64/qt6/plugins/plasma/network/vpn/plasmanetworkmanagement_xrayui.so
```

В **Параметры системы → Сеть → VPN** появится тип **Xray VLESS**, профиль `VPND` подключается без *missing support*.

### Обновление NM-плагина после правок secrets

Если подключение из Plasma падает с `final secrets request failed to provide sufficient secrets`, обновите Go-бэкенд:

```bash
task build && sudo ./scripts/install.sh
```

---

## 4. Создание VPN-профиля

### Через `nm-xray-setup` (рекомендуется)

Посмотреть узлы подписки:

```bash
nm-xray-setup --sub 'https://vpnd.io/subscription/vless/<token>/?ru=1' --list
```

Создать профиль с выбранным узлом:

```bash
nm-xray-setup \
  --sub 'https://vpnd.io/subscription/vless/<token>/?ru=1' \
  --name 'VPND' \
  --node 'Germany'
```

`--node` принимает ID узла или часть имени (например `Berlin`, `Netherlands`).

### Через KDE Plasma (после установки UI-плагина)

1. **Параметры системы → Сеть → VPN → Добавить**
2. Выберите **Xray VLESS**
3. Укажите URL подписки и нажмите **Select server…**
4. Сохраните профиль

### Через nmcli вручную

```bash
nmcli connection add type vpn \
  con-name "VPND" \
  ifname "*" \
  vpn.service-type org.freedesktop.NetworkManager.xray \
  vpn.data "subscription-url=https://vpnd.io/subscription/vless/<token>/?ru=1,selected-node-id=<node-id>,selected-node-name=Germany"
```

---

## 5. Подключение к VPN

### Из терминала

```bash
nmcli connection up 'VPND'
```

Отключение:

```bash
nmcli connection down 'VPND'
```

Статус:

```bash
nmcli connection show --active
nmcli -f VPN.CONFIG,VPN.TYPE con show VPND
```

### Из графического интерфейса

**GNOME (Настройки):**

1. **Настройки → Сеть → VPN**
2. Выберите профиль **VPND**
3. Включите переключатель **Подключить**

**KDE Plasma (Параметры системы):**

1. **Сеть → VPN**
2. Выберите **VPND** → **Подключить**

> Требуется установленный UI-плагин из раздела 3.

Если узел не был задан в профиле, при подключении откроется диалог выбора сервера (`nm-xray-auth-dialog` / кнопка **Select server…** в Plasma).

---

## 6. Смена узла подключения

### Способ 1 — пересоздать профиль

```bash
nmcli connection delete VPND

nm-xray-setup \
  --sub 'https://vpnd.io/subscription/vless/<token>/?ru=1' \
  --name 'VPND' \
  --node 'Netherlands'
```

### Способ 2 — изменить `vpn.data`

```bash
nmcli connection modify VPND \
  vpn.data "subscription-url=https://vpnd.io/subscription/vless/<token>/?ru=1,selected-node-id=<new-node-id>,selected-node-name=Netherlands"
```

### Способ 3 — через редактор Plasma

Откройте профиль VPN → вкладка **Xray VLESS** → **Select server…**

Список ID узлов:

```bash
nm-xray-setup --sub '<url>' --list
# или
nm-xrayctl sub fetch '<url>'
```

---

## 7. Настройка пути к xray

По умолчанию daemon ищет `xray` в `PATH` root (обычно включает `/usr/local/bin`).

Чтобы указать явный путь, отредактируйте unit:

```bash
sudo systemctl edit nm-xrayd
```

Добавьте:

```ini
[Service]
Environment=NM_XRAYD_XRAY_BINARY=/usr/local/bin/xray
```

Применить:

```bash
sudo systemctl daemon-reload
sudo systemctl restart nm-xrayd
```

---

## 8. Обновление компонентов

| Компонент | Как обновить |
|-----------|--------------|
| **nm-xrayd / NM plugin** | `git pull` → `task build` → `sudo ./scripts/install.sh` |
| **Plasma UI plugin** | `git pull` → `sudo ./scripts/install-plasma-nm-xray.sh` → перелогин в KDE |
| **xray-core** | Заменить бинарник → `nmcli connection down VPND && nmcli connection up VPND` |
| **Список узлов** | Обновляется при connect; принудительно: `nm-xrayctl sub fetch '<url>'` |

Подписка кэшируется в `/var/lib/nm-xrayd/subscriptions/`.

---

## 9. Удаление

```bash
nmcli connection down VPND 2>/dev/null || true
nmcli connection delete VPND 2>/dev/null || true

sudo systemctl disable --now nm-xrayd
sudo task uninstall
sudo rm -f /usr/lib64/qt6/plugins/plasma/network/vpn/plasmanetworkmanagement_xrayui.so
sudo systemctl reload dbus
nmcli general reload
```

---

## 10. Устранение неполадок

### Plasma: `VPN "org.freedesktop.NetworkManager.xray" not found, skipping`

KDE не видит UI-плагин. Это **не** проблема PATH или xray.

```bash
# Установите UI-плагин (раздел 3)
task install:plasma
kquitapp6 plasmashell && plasmashell &
```

Временный обход — подключение через `nmcli connection up VPND`.

### `nm-xrayd` не запускается

```bash
sudo journalctl -u nm-xrayd -n 50 --no-pager
```

Частые причины:

- D-Bus policy не установлен → повторите `sudo ./scripts/install.sh`
- имя `org.freedesktop.nm_xrayd` занято → `sudo systemctl restart dbus`

### VPN не подключается: `xray not found`

```bash
sudo which xray
sudo xray version
```

Укажите `NM_XRAYD_XRAY_BINARY` (см. раздел 7).

### `final secrets request failed to provide sufficient secrets`

Частые причины:

1. **Старый `nm-xray-vpn` всё ещё в памяти** — NetworkManager не перезапускает VPN-плагин после `install.sh`. Проверка:

```bash
stat /usr/libexec/nm-xray-vpn /proc/$(pgrep -x nm-xray-vpn)/exe
# время запуска процесса должно быть не раньше времени установки бинарника
```

Перезапуск:

```bash
sudo pkill -x nm-xray-vpn
# или
sudo systemctl restart NetworkManager
```

2. **Устаревший бэкенд** — обновите и переустановите:

```bash
task build && sudo ./scripts/install.sh
```

3. **В профиле нет `vpn.secrets`** — пересоздайте профиль или добавьте secrets вручную:

```bash
nmcli connection modify VPND \
  vpn.secrets "subscription-url=<url>,selected-node-id=<id>,selected-node-name=<name>"
```

Проверка:

```bash
nmcli -f vpn.data,vpn.secrets con show VPND
journalctl -b --no-pager | grep nm-xray-vpn
```

### Подписка не парсится

```bash
nm-xrayctl sub fetch 'https://vpnd.io/subscription/vless/<token>/?ru=1'
```

### Нет маршрута / нет интернета после connect

```bash
ip rule list
ip route show table 1001
ip link show xray0
```

Отключите VPN и проверьте rollback:

```bash
nmcli connection down VPND
```

### Диалог выбора узла не появляется

Установите `zenity` (для `nm-xray-auth-dialog`):

```bash
# Fedora
sudo dnf install zenity

# Debian/Ubuntu
sudo apt install zenity
```

### Проверка D-Bus daemon

```bash
busctl call org.freedesktop.nm_xrayd /org/freedesktop/nm_xrayd \
  org.freedesktop.nm_xrayd GetStatus
```

---

## 11. Компоненты проекта

| Компонент | Путь после установки | Назначение |
|-----------|----------------------|------------|
| `nm-xrayd` | `/usr/libexec/nm-xrayd` | D-Bus daemon, xray, routing |
| `nm-xray-vpn` | `/usr/libexec/nm-xray-vpn` | NM VPN plugin (запускается NM) |
| `nm-xray-setup` | `/usr/bin/nm-xray-setup` | Создание VPN-профиля |
| `nm-xray-auth-dialog` | `/usr/libexec/nm-xray-auth-dialog` | Выбор узла (zenity) |
| `nm-xrayctl` | `/usr/bin/nm-xrayctl` | CLI для отладки |
| `plasmanetworkmanagement_xrayui.so` | `/usr/lib64/qt6/plugins/plasma/network/vpn/` | UI-плагин KDE Plasma |

---

## 12. Быстрый старт (vpnd.io)

```bash
# 1. Установить xray
sudo curl -L https://github.com/XTLS/Xray-core/releases/latest/download/Xray-linux-64.zip -o /tmp/xray.zip
sudo unzip -o /tmp/xray.zip -d /usr/local/bin/
sudo chmod +x /usr/local/bin/xray

# 2. Установить NM-плагин
git clone <URL-репозитория> networkmanager-vless && cd networkmanager-vless
task build && sudo ./scripts/install.sh

# 3. (KDE) UI-плагин для Plasma
sudo dnf install cmake gcc-c++ qt6-qtbase-devel \
  kf6-kcoreaddons-devel kf6-ki18n-devel kf6-kwidgetsaddons-devel \
  kf6-networkmanager-qt-devel
sudo ./scripts/install-plasma-nm-xray.sh
# перелогин в KDE

# 4. Создать профиль
nm-xray-setup \
  --sub 'https://vpnd.io/subscription/vless/e11d0851d2c1727d1878be532ebcc9a23a4696ad487a73c0635b3fa07aca552c/?ru=1' \
  --name 'VPND' \
  --node 'Germany'

# 5. Подключить (терминал или Plasma/GNOME)
nmcli connection up 'VPND'
```

---

## Разработка

```bash
task build          # сборка Go-бинарников
task test           # тесты
task check          # build + test
task build:plasma   # сборка KDE UI-плагина
task install:plasma # сборка + установка UI-плагина
task dev:daemon     # локальный daemon (session bus)
```

Подробнее — в [AGENTS.md](AGENTS.md).

Планы развития — в [plans/](plans/).
