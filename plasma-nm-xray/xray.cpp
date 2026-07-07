/* SPDX-License-Identifier: LGPL-2.1-or-later */

#include "xray.h"
#include "xrayauth.h"
#include "xraywidget.h"

#include <KPluginFactory>

K_PLUGIN_CLASS_WITH_JSON(XrayUiPlugin, "plasmanetworkmanagement_xrayui.json")

XrayUiPlugin::XrayUiPlugin(QObject *parent, const QVariantList &)
    : VpnUiPlugin(parent)
{
}

XrayUiPlugin::~XrayUiPlugin() = default;

SettingWidget *XrayUiPlugin::widget(const NetworkManager::VpnSetting::Ptr &setting, QWidget *parent)
{
    return new XrayWidget(setting, parent);
}

SettingWidget *XrayUiPlugin::askUser(const NetworkManager::VpnSetting::Ptr &setting, const QStringList &hints, QWidget *parent)
{
    return new XrayAuthDialog(setting, hints, parent);
}

QString XrayUiPlugin::suggestedFileName(const NetworkManager::ConnectionSettings::Ptr &connection) const
{
    Q_UNUSED(connection);
    return {};
}

#include "xray.moc"
