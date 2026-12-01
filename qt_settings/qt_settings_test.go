package qt_settings

import (
	"path/filepath"
	"testing"

	qt "github.com/mappu/miqt/qt6"
)

// Claves con acentos y ñ, guardadas en un INI y leídas de nuevo desde otro QSettings (como al reabrir la app).
func TestStringsAndBoolsSurviveReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ajustes.ini")
	q := qt.NewQSettings4(path, qt.QSettings__IniFormat)
	SetString(q, "servidor/año", "192.168.1.11")
	SetString(q, "último_directorio", "/Users/ana/Señales")
	SetBool(q, "ajustar", true)
	SetBool(q, "doble_cara", false)
	q.Sync()

	again := qt.NewQSettings4(path, qt.QSettings__IniFormat)
	if got := String(again, "servidor/año"); got != "192.168.1.11" {
		t.Errorf("servidor/año = %q", got)
	}
	if got := String(again, "último_directorio"); got != "/Users/ana/Señales" {
		t.Errorf("último_directorio = %q", got)
	}
	if !Bool(again, "ajustar") || Bool(again, "doble_cara") {
		t.Errorf("booleanos: ajustar %v, doble_cara %v", Bool(again, "ajustar"), Bool(again, "doble_cara"))
	}
	if String(again, "no_existe") != "" || Bool(again, "no_existe") {
		t.Error("una clave que no existe debe dar vacío y false")
	}
}
