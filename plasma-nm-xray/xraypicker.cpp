/* SPDX-License-Identifier: LGPL-2.1-or-later */

#include "xraypicker.h"

#include <QDBusConnection>
#include <QDBusInterface>
#include <QDBusReply>
#include <QDialog>
#include <QDialogButtonBox>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QLabel>
#include <QListWidget>
#include <QMessageBox>
#include <QVBoxLayout>

namespace
{
struct NodeEntry {
    QString id;
    QString name;
};

bool fetchNodes(const QString &subscriptionUrl, QList<NodeEntry> *nodes, QString *error)
{
    QDBusConnection bus = QDBusConnection::systemBus();
    QDBusInterface iface(QStringLiteral("org.freedesktop.nm_xrayd"),
                         QStringLiteral("/org/freedesktop/nm_xrayd"),
                         QStringLiteral("org.freedesktop.nm_xrayd"),
                         bus);
    if (!iface.isValid()) {
        *error = QObject::tr("Cannot reach nm-xrayd on D-Bus. Is nm-xrayd.service running?");
        return false;
    }

    QDBusReply<QString> subReply = iface.call(QStringLiteral("SubscriptionRefresh"), subscriptionUrl);
    if (!subReply.isValid()) {
        *error = subReply.error().message();
        return false;
    }

    QDBusReply<QString> nodesReply = iface.call(QStringLiteral("SubscriptionNodes"), subReply.value());
    if (!nodesReply.isValid()) {
        *error = nodesReply.error().message();
        return false;
    }

    const QJsonDocument doc = QJsonDocument::fromJson(nodesReply.value().toUtf8());
    if (!doc.isArray()) {
        *error = QObject::tr("Invalid node list from nm-xrayd.");
        return false;
    }

    nodes->clear();
    for (const QJsonValue &value : doc.array()) {
        if (!value.isObject()) {
            continue;
        }
        const QJsonObject obj = value.toObject();
        NodeEntry entry;
        entry.id = obj.value(QStringLiteral("id")).toString();
        entry.name = obj.value(QStringLiteral("name")).toString();
        if (entry.name.isEmpty()) {
            const QString address = obj.value(QStringLiteral("address")).toString();
            const int port = obj.value(QStringLiteral("port")).toInt();
            if (!address.isEmpty() && port > 0) {
                entry.name = QStringLiteral("%1:%2").arg(address).arg(port);
            } else {
                entry.name = entry.id;
            }
        }
        if (!entry.id.isEmpty()) {
            nodes->append(entry);
        }
    }

    if (nodes->isEmpty()) {
        *error = QObject::tr("Subscription contains no nodes.");
        return false;
    }
    return true;
}
}

bool XrayPicker::pickNode(const QString &subscriptionUrl, QWidget *parent, QString *nodeId, QString *nodeName)
{
    if (subscriptionUrl.isEmpty()) {
        QMessageBox::warning(parent, QObject::tr("Xray VLESS"), QObject::tr("Subscription URL is required."));
        return false;
    }

    QList<NodeEntry> nodes;
    QString error;
    if (!fetchNodes(subscriptionUrl, &nodes, &error)) {
        QMessageBox::critical(parent, QObject::tr("Xray VLESS"), error);
        return false;
    }

    QDialog dialog(parent);
    dialog.setWindowTitle(QObject::tr("Select VPN Server"));
    dialog.resize(520, 420);

    auto *layout = new QVBoxLayout(&dialog);
    layout->addWidget(new QLabel(QObject::tr("Choose a node from the subscription:")));

    auto *list = new QListWidget(&dialog);
    for (const NodeEntry &entry : nodes) {
        auto *item = new QListWidgetItem(entry.name);
        item->setData(Qt::UserRole, entry.id);
        item->setData(Qt::UserRole + 1, entry.name);
        list->addItem(item);
    }
    list->setCurrentRow(0);
    layout->addWidget(list);

    auto *buttons = new QDialogButtonBox(QDialogButtonBox::Ok | QDialogButtonBox::Cancel, &dialog);
    QObject::connect(buttons, &QDialogButtonBox::accepted, &dialog, &QDialog::accept);
    QObject::connect(buttons, &QDialogButtonBox::rejected, &dialog, &QDialog::reject);
    QObject::connect(list, &QListWidget::itemDoubleClicked, &dialog, &QDialog::accept);
    layout->addWidget(buttons);

    if (dialog.exec() != QDialog::Accepted) {
        return false;
    }

    const QListWidgetItem *selected = list->currentItem();
    if (!selected) {
        return false;
    }

    if (nodeId) {
        *nodeId = selected->data(Qt::UserRole).toString();
    }
    if (nodeName) {
        *nodeName = selected->data(Qt::UserRole + 1).toString();
    }
    return true;
}
