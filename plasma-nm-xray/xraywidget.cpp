/* SPDX-License-Identifier: LGPL-2.1-or-later */

#include "xraywidget.h"
#include "ui_xraywidget.h"

#include "nm-xray-service.h"
#include "xraypicker.h"

#include <NetworkManagerQt/Setting>

#include <QDBusMetaType>

XrayWidget::XrayWidget(const NetworkManager::VpnSetting::Ptr &setting, QWidget *parent, Qt::WindowFlags f)
    : SettingWidget(setting, parent, f)
    , m_ui(new Ui::XrayWidget)
    , m_setting(setting)
{
    qDBusRegisterMetaType<NMStringMap>();

    m_ui->setupUi(this);
    watchChangedSetting();

    connect(m_ui->le_subscriptionUrl, &QLineEdit::textChanged, this, &XrayWidget::slotWidgetChanged);
    connect(m_ui->btn_pickNode, &QPushButton::clicked, this, &XrayWidget::pickNode);

    KAcceleratorManager::manage(this);

    if (setting && !setting->isNull()) {
        loadConfig(setting);
    }
}

XrayWidget::~XrayWidget()
{
    delete m_ui;
}

void XrayWidget::loadConfig(const NetworkManager::Setting::Ptr &setting)
{
    Q_UNUSED(setting);

    const NMStringMap data = m_setting->data();
    m_ui->le_subscriptionUrl->setText(data.value(QLatin1String(NM_XRAY_KEY_SUBSCRIPTION_URL)));
    m_selectedNodeId = data.value(QLatin1String(NM_XRAY_KEY_SELECTED_NODE_ID));
    m_selectedNodeName = data.value(QLatin1String(NM_XRAY_KEY_SELECTED_NODE));
    if (!m_selectedNodeName.isEmpty()) {
        m_ui->lbl_node->setText(m_selectedNodeName);
    } else if (!m_selectedNodeId.isEmpty()) {
        m_ui->lbl_node->setText(m_selectedNodeId);
    } else {
        m_ui->lbl_node->setText(tr("Not selected"));
    }
}

QVariantMap XrayWidget::setting() const
{
    NetworkManager::VpnSetting setting;
    setting.setServiceType(QLatin1String(NM_DBUS_SERVICE_XRAY));

    NMStringMap data;
    const QString subUrl = m_ui->le_subscriptionUrl->text().trimmed();
    if (!subUrl.isEmpty()) {
        data.insert(QLatin1String(NM_XRAY_KEY_SUBSCRIPTION_URL), subUrl);
    }
    if (!m_selectedNodeId.isEmpty()) {
        data.insert(QLatin1String(NM_XRAY_KEY_SELECTED_NODE_ID), m_selectedNodeId);
    }
    if (!m_selectedNodeName.isEmpty()) {
        data.insert(QLatin1String(NM_XRAY_KEY_SELECTED_NODE), m_selectedNodeName);
    }

    setting.setData(data);
    return setting.toMap();
}

bool XrayWidget::isValid() const
{
    return !m_ui->le_subscriptionUrl->text().trimmed().isEmpty() && !m_selectedNodeId.isEmpty();
}

void XrayWidget::pickNode()
{
    QString nodeId;
    QString nodeName;
    if (!XrayPicker::pickNode(m_ui->le_subscriptionUrl->text().trimmed(), this, &nodeId, &nodeName)) {
        return;
    }
    m_selectedNodeId = nodeId;
    m_selectedNodeName = nodeName;
    m_ui->lbl_node->setText(nodeName);
    slotWidgetChanged();
}
