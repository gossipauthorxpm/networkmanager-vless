/* SPDX-License-Identifier: LGPL-2.1-or-later */

#include "xrayruntime.h"

#include "nm-xray-service.h"

#include <NetworkManagerQt/ActiveConnection>
#include <NetworkManagerQt/Manager>
#include <NetworkManagerQt/VpnSetting>

bool XrayRuntime::isVpnActive()
{
    const NetworkManager::ActiveConnection::List list = NetworkManager::activeConnections();
    for (const NetworkManager::ActiveConnection::Ptr &ac : list) {
        if (!ac || !ac->vpn()) {
            continue;
        }

        const auto state = ac->state();
        if (state != NetworkManager::ActiveConnection::Activating && state != NetworkManager::ActiveConnection::Activated) {
            continue;
        }

        const NetworkManager::Connection::Ptr conn = ac->connection();
        if (!conn) {
            continue;
        }

        const NetworkManager::ConnectionSettings::Ptr settings = conn->settings();
        if (!settings) {
            continue;
        }

        const NetworkManager::VpnSetting::Ptr vpn =
            settings->setting(NetworkManager::Setting::Vpn).staticCast<NetworkManager::VpnSetting>();
        if (!vpn || vpn->serviceType() != QLatin1String(NM_DBUS_SERVICE_XRAY)) {
            continue;
        }

        return true;
    }

    return false;
}
