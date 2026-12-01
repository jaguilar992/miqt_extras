# miqt_extras

Ayudantes para apps de escritorio en Go con [miqt](https://github.com/mappu/miqt) (Qt 6).

| Paquete | Qué hace |
|---|---|
| `qt_async` | Corre trabajo en goroutines y entrega el resultado en el hilo de Qt (`Run`); con un botón ocupado mientras tanto (`RunBusy`); descarta lo que llegue después de cerrar la ventana (`Background.Stop`); `After(ms, fn)` como `QTimer::singleShot`. |
| `qt_settings` | `String`, `Bool`, `SetString` y `SetBool` sobre `QSettings` con claves UTF-8. Los métodos de miqt que reciben la clave como `QAnyStringView` la arman sobre un `QString` temporal ya destruido (memoria liberada); aquí pasa por un puente en C++. |

```go
import (
	"github.com/jaguilar992/miqt_extras/qt_async"
	"github.com/jaguilar992/miqt_extras/qt_settings"
)

var background qt_async.Background // en la ventana; background.Stop() al cerrarla

qt_async.RunBusy(&background, printButton, "Enviando...",
	func() (int, error) { return enviar(ctx) },            // en otra goroutine
	func(id int) { mostrar(id) },                          // en el hilo de Qt
	func(err error) { mostrarError(err) })

host := qt_settings.String(settings, "servidor")
qt_settings.SetBool(settings, "ajustar_a_la_página", true)
```

## Compilar y probar

Necesita Qt 6 con pkg-config (`Qt6Core`, `Qt6Widgets`) y cgo. El Qt oficial de macOS no trae los `.pc`:
`scripts/qt_pkgconfig.sh` los genera.

```sh
eval "$(scripts/qt_pkgconfig.sh ~/Qt/6.11.3/macos)"
CGO_CXXFLAGS="-O2 -include arm_acle.h" go test ./...   # en Apple Silicon con Qt 6.8+ (declara __yield)
```

Las pruebas de `qt_async` corren una `QApplication` sin pantalla (`QT_QPA_PLATFORM=offscreen`).

Licencia MIT.
