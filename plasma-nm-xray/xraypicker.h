/* SPDX-License-Identifier: LGPL-2.1-or-later */

#ifndef PLASMA_NM_XRAY_PICKER_H
#define PLASMA_NM_XRAY_PICKER_H

#include <QString>

class QWidget;

namespace XrayPicker
{
bool pickNode(const QString &subscriptionUrl, QWidget *parent, QString *nodeId, QString *nodeName);
}

#endif
