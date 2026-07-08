/* SPDX-License-Identifier: LGPL-2.1-or-later */

#include "xraywidget.h"
#include "ui_xraywidget.h"

#include "nm-xray-service.h"
#include "xraypicker.h"
#include "xrayruntime.h"

#include <NetworkManagerQt/Manager>
#include <NetworkManagerQt/Setting>

#include <QDBusMetaType>
#include <QShowEvent>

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

    if (NetworkManager::Notifier *nm = NetworkManager::notifier()) {
        connect(nm, &NetworkManager::Notifier::activeConnectionAdded, this, [this](const QString &) {
            updateNodePickerState();
        });
        connect(nm, &NetworkManager::Notifier::activeConnectionRemoved, this, [this](const QString &) {
            updateNodePickerState();
        });
        connect(nm, &NetworkManager::Notifier::activeConnectionsChanged, this, [this]() {
            updateNodePickerState();
        });
    }

    updateNodePickerState();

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
    const NMStringMap secrets = m_setting->secrets();

    auto value = [&](const char *key) -> QString {
        const QString fromData = data.value(QLatin1String(key));
        if (!fromData.isEmpty()) {
            return fromData;
        }
        return secrets.value(QLatin1String(key));
    };

    m_ui->le_subscriptionUrl->setText(value(NM_XRAY_KEY_SUBSCRIPTION_URL));
    m_selectedNodeId = value(NM_XRAY_KEY_SELECTED_NODE_ID);
    m_selectedNodeName = value(NM_XRAY_KEY_SELECTED_NODE);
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
    setting.setSecrets(data);
    return setting.toMap();
}

bool XrayWidget::isValid() const
{
    return !m_ui->le_subscriptionUrl->text().trimmed().isEmpty() && !m_selectedNodeId.isEmpty();
}

void XrayWidget::showEvent(QShowEvent *event)
{
    SettingWidget::showEvent(event);
    updateNodePickerState();
}

void XrayWidget::updateNodePickerState()
{
    const bool active = XrayRuntime::isVpnActive();
    m_ui->btn_pickNode->setEnabled(!active);
    if (active) {
        m_ui->btn_pickNode->setToolTip(tr("Disconnect the VPN before selecting another server."));
    } else {
        m_ui->btn_pickNode->setToolTip(QString());
    }
}

void XrayWidget::pickNode()
{
    if (!m_ui->btn_pickNode->isEnabled()) {
        return;
    }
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
