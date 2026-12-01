// Puente mínimo a QSettings con claves en UTF-8.
// miqt construye QAnyStringView sobre un QString temporal que se destruye antes de usarse (la clave queda
// apuntando a memoria liberada); aquí la clave vive durante toda la llamada.
#ifdef __cplusplus
extern "C" {
#endif

char *qt_settings_string(void *settings, const char *key);
int qt_settings_bool(void *settings, const char *key);
void qt_settings_set_string(void *settings, const char *key, const char *value);
void qt_settings_set_bool(void *settings, const char *key, int value);

#ifdef __cplusplus
}
#endif
