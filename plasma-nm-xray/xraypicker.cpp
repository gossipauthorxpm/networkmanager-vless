/* SPDX-License-Identifier: LGPL-2.1-or-later */

#include "xraypicker.h"

#include <QCoreApplication>
#include <QFile>
#include <QMessageBox>
#include <QProcess>
#include <QStandardPaths>

namespace
{
QString authDialogBinary()
{
    const QStringList candidates = {
        QStringLiteral("/usr/libexec/nm-xray-auth-dialog"),
        QStringLiteral("/usr/local/libexec/nm-xray-auth-dialog"),
    };
    for (const QString &path : candidates) {
        if (QFile::exists(path)) {
            return path;
        }
    }
    const QString inPath = QStandardPaths::findExecutable(QStringLiteral("nm-xray-auth-dialog"));
    return inPath;
}
}

bool XrayPicker::pickNode(const QString &subscriptionUrl, QWidget *parent, QString *nodeId, QString *nodeName)
{
    if (subscriptionUrl.isEmpty()) {
        QMessageBox::warning(parent, QObject::tr("Xray VLESS"), QObject::tr("Subscription URL is required."));
        return false;
    }

    const QString binary = authDialogBinary();
    if (binary.isEmpty()) {
        QMessageBox::critical(parent, QObject::tr("Xray VLESS"), QObject::tr("nm-xray-auth-dialog was not found."));
        return false;
    }

    QProcess proc;
    proc.setProgram(binary);
    proc.setArguments({QStringLiteral("--sub"), subscriptionUrl});
    proc.start();
    if (!proc.waitForStarted()) {
        QMessageBox::critical(parent, QObject::tr("Xray VLESS"), QObject::tr("Failed to start node picker."));
        return false;
    }
    if (!proc.waitForFinished(-1)) {
        QMessageBox::warning(parent, QObject::tr("Xray VLESS"), QObject::tr("Node selection was cancelled."));
        return false;
    }
    if (proc.exitStatus() != QProcess::NormalExit || proc.exitCode() != 0) {
        return false;
    }

    const QString id = QString::fromUtf8(proc.readAllStandardOutput()).trimmed();
    if (id.isEmpty()) {
        return false;
    }

    if (nodeId) {
        *nodeId = id;
    }
    if (nodeName) {
        *nodeName = id;
    }
    return true;
}
