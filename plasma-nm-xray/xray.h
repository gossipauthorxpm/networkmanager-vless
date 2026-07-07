/* SPDX-License-Identifier: LGPL-2.1-or-later */

#ifndef PLASMA_NM_XRAY_H
#define PLASMA_NM_XRAY_H

#include "vpnuiplugin.h"

class Q_DECL_EXPORT XrayUiPlugin : public VpnUiPlugin
{
    Q_OBJECT
public:
    explicit XrayUiPlugin(QObject *parent = nullptr, const QVariantList & = QVariantList());
    ~XrayUiPlugin() override;

    SettingWidget *widget(const NetworkManager::VpnSetting::Ptr &setting, QWidget *parent) override;
    SettingWidget *askUser(const NetworkManager::VpnSetting::Ptr &setting, const QStringList &hints, QWidget *parent) override;
    QString suggestedFileName(const NetworkManager::ConnectionSettings::Ptr &connection) const override;
};

#endif
