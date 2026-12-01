// Package qt_settings lee y escribe QSettings (miqt) con claves en UTF-8.
//
// Los métodos de miqt que reciben la clave como QAnyStringView la arman sobre un QString temporal que se
// destruye antes de usarse: la clave queda apuntando a memoria liberada y a veces se lee o se escribe otra.
// Estas funciones pasan la clave por un puente en C++ donde vive durante toda la llamada.
package qt_settings

/*
#cgo CXXFLAGS: -std=c++17
#cgo pkg-config: Qt6Core
#include <stdlib.h>
#include "qt_settings.h"
*/
import "C"

import (
	"unsafe"

	qt "github.com/mappu/miqt/qt6"
)

// String es el valor de key como texto ("" si no existe).
func String(q *qt.QSettings, key string) string {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	value := C.qt_settings_string(q.UnsafePointer(), cKey)
	defer C.free(unsafe.Pointer(value))
	return C.GoString(value)
}

// Bool es el valor de key como booleano (false si no existe).
func Bool(q *qt.QSettings, key string) bool {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	return C.qt_settings_bool(q.UnsafePointer(), cKey) != 0
}

// SetString guarda value en key.
func SetString(q *qt.QSettings, key, value string) {
	cKey, cValue := C.CString(key), C.CString(value)
	defer C.free(unsafe.Pointer(cKey))
	defer C.free(unsafe.Pointer(cValue))
	C.qt_settings_set_string(q.UnsafePointer(), cKey, cValue)
}

// SetBool guarda value en key.
func SetBool(q *qt.QSettings, key string, value bool) {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	flag := C.int(0)
	if value {
		flag = 1
	}
	C.qt_settings_set_bool(q.UnsafePointer(), cKey, flag)
}
