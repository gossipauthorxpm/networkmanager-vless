/* SPDX-License-Identifier: LGPL-2.1-or-later */

#ifndef PLASMA_NM_XRAY_WIDGET_H
#define PLASMA_NM_XRAY_WIDGET_H

#include <NetworkManagerQt/VpnSetting>

#include "settingwidget.h"

class QShowEvent;

namespace Ui
{
class XrayWidget;
}

class XrayWidget : public SettingWidget
{
    Q_OBJECT
public:
    explicit XrayWidget(const NetworkManager::VpnSetting::Ptr &setting, QWidget *parent = nullptr, Qt::WindowFlags f = {});
    ~XrayWidget() override;

    void loadConfig(const NetworkManager::Setting::Ptr &setting) override;
    QVariantMap setting() const override;
    bool isValid() const override;

protected:
    void showEvent(QShowEvent *event) override;

private Q_SLOTS:
    void pickNode();

private:
    void updateNodePickerState();
    Ui::XrayWidget *const m_ui;
    NetworkManager::VpnSetting::Ptr m_setting;
    QString m_selectedNodeId;
    QString m_selectedNodeName;
};

#endif
