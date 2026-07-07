/* SPDX-License-Identifier: LGPL-2.1-or-later */

#ifndef PLASMA_NM_XRAY_AUTH_H
#define PLASMA_NM_XRAY_AUTH_H

#include <NetworkManagerQt/VpnSetting>

#include "settingwidget.h"

namespace Ui
{
class XrayAuth;
}

class XrayAuthDialog : public SettingWidget
{
    Q_OBJECT
public:
    explicit XrayAuthDialog(const NetworkManager::VpnSetting::Ptr &setting, const QStringList &hints, QWidget *parent = nullptr);
    ~XrayAuthDialog() override;

    QVariantMap setting() const override;

private Q_SLOTS:
    void pickNode();

private:
    Ui::XrayAuth *const m_ui;
    NetworkManager::VpnSetting::Ptr m_setting;
    QString m_selectedNodeId;
    QString m_selectedNodeName;
};

#endif
