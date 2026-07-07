/* SPDX-License-Identifier: LGPL-2.1-or-later */

#include "xrayauth.h"
#include "ui_xrayauth.h"

#include "nm-xray-service.h"
#include "xraypicker.h"

#include <QDBusMetaType>

XrayAuthDialog::XrayAuthDialog(const NetworkManager::VpnSetting::Ptr &setting, const QStringList &hints, QWidget *parent)
    : SettingWidget(setting, hints, parent)
    , m_ui(new Ui::XrayAuth)
    , m_setting(setting)
{
    qDBusRegisterMetaType<NMStringMap>();

    m_ui->setupUi(this);
    m_ui->le_subscriptionUrl->setText(m_setting->data().value(QLatin1String(NM_XRAY_KEY_SUBSCRIPTION_URL)));
    m_selectedNodeId = m_setting->data().value(QLatin1String(NM_XRAY_KEY_SELECTED_NODE_ID));
    m_selectedNodeName = m_setting->data().value(QLatin1String(NM_XRAY_KEY_SELECTED_NODE));
    if (!m_selectedNodeName.isEmpty()) {
        m_ui->lbl_node->setText(m_selectedNodeName);
    } else if (!m_selectedNodeId.isEmpty()) {
        m_ui->lbl_node->setText(m_selectedNodeId);
    }

    connect(m_ui->btn_pickNode, &QPushButton::clicked, this, &XrayAuthDialog::pickNode);

    KAcceleratorManager::manage(this);
}

XrayAuthDialog::~XrayAuthDialog()
{
    delete m_ui;
}

QVariantMap XrayAuthDialog::setting() const
{
    NMStringMap secrets;
    const QString subUrl = m_ui->le_subscriptionUrl->text().trimmed();

    if (!subUrl.isEmpty()) {
        secrets.insert(QLatin1String(NM_XRAY_KEY_SUBSCRIPTION_URL), subUrl);
    }
    if (!m_selectedNodeId.isEmpty()) {
        secrets.insert(QLatin1String(NM_XRAY_KEY_SELECTED_NODE_ID), m_selectedNodeId);
    }
    if (!m_selectedNodeName.isEmpty()) {
        secrets.insert(QLatin1String(NM_XRAY_KEY_SELECTED_NODE), m_selectedNodeName);
    }

    QVariantMap result;
    if (!secrets.isEmpty()) {
        result.insert(QStringLiteral("secrets"), QVariant::fromValue<NMStringMap>(secrets));
    }
    return result;
}

void XrayAuthDialog::pickNode()
{
    QString nodeId;
    QString nodeName;
    if (!XrayPicker::pickNode(m_ui->le_subscriptionUrl->text().trimmed(), this, &nodeId, &nodeName)) {
        return;
    }
    m_selectedNodeId = nodeId;
    m_selectedNodeName = nodeName;
    m_ui->lbl_node->setText(nodeName);
}
