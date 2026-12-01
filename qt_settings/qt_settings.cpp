#include <QSettings>
#include <QString>
#include <cstdlib>
#include <cstring>

#include "qt_settings.h"

static QSettings *settings_of(void *settings) { return static_cast<QSettings *>(settings); }

char *qt_settings_string(void *settings, const char *key) {
    const QByteArray value = settings_of(settings)->value(QString::fromUtf8(key)).toString().toUtf8();
    char *out = static_cast<char *>(std::malloc(value.size() + 1));
    std::memcpy(out, value.constData(), value.size());
    out[value.size()] = '\0';
    return out;
}

int qt_settings_bool(void *settings, const char *key) {
    return settings_of(settings)->value(QString::fromUtf8(key)).toBool() ? 1 : 0;
}

void qt_settings_set_string(void *settings, const char *key, const char *value) {
    settings_of(settings)->setValue(QString::fromUtf8(key), QString::fromUtf8(value));
}

void qt_settings_set_bool(void *settings, const char *key, int value) {
    settings_of(settings)->setValue(QString::fromUtf8(key), value != 0);
}
