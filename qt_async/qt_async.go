// Package qt_async ejecuta trabajo en goroutines y entrega el resultado en el hilo de Qt (miqt), con la
// opción de dejar un botón ocupado mientras tanto. Cuando la ventana se cierra (Background.Stop), los
// resultados que lleguen después se descartan en vez de tocar widgets que ya no existen.
package qt_async

import (
	"sync/atomic"

	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
)

// Background ejecuta trabajo en goroutines y entrega el resultado en el hilo de Qt.
// Cuando la ventana se cierra (Stop), los resultados pendientes se descartan en vez de tocar widgets
// que ya no existen.
type Background struct{ stopped atomic.Bool }

// Stop descarta los resultados que lleguen después.
func (b *Background) Stop() { b.stopped.Store(true) }

func (b *Background) deliver(callback func()) {
	mainthread.Start(func() {
		if !b.stopped.Load() {
			callback()
		}
	})
}

// Run ejecuta fn fuera del hilo de la interfaz; done o failed (pueden ser nil) corren en el hilo de Qt.
func Run[T any](b *Background, fn func() (T, error), done func(T), failed func(error)) {
	go func() {
		result, err := fn()
		switch {
		case err != nil && failed != nil:
			b.deliver(func() { failed(err) })
		case err == nil && done != nil:
			b.deliver(func() { done(result) })
		}
	}()
}

// RunBusy es Run con un botón ocupado (deshabilitado y con otro texto) hasta que termina.
func RunBusy[T any](b *Background, button *qt.QPushButton, busyText string, fn func() (T, error),
	done func(T), failed func(error)) {
	busy := NewBusyButton(button, busyText)
	Run(b, fn, func(result T) {
		busy.Done()
		if done != nil {
			done(result)
		}
	}, func(err error) {
		busy.Done()
		if failed != nil {
			failed(err)
		}
	})
}

// BusyButton deshabilita un botón y cambia su texto hasta Done().
type BusyButton struct {
	button   *qt.QPushButton
	original string
}

// NewBusyButton deshabilita button y le pone text.
func NewBusyButton(button *qt.QPushButton, text string) *BusyButton {
	busy := &BusyButton{button: button, original: button.Text()}
	button.SetEnabled(false)
	button.SetText(text)
	return busy
}

// SetText cambia el texto mientras sigue ocupado (p. ej. "Reversos...").
func (b *BusyButton) SetText(text string) { b.button.SetText(text) }

// Done devuelve el texto original y lo habilita.
func (b *BusyButton) Done() {
	b.button.SetText(b.original)
	b.button.SetEnabled(true)
}

// After ejecuta fn en el hilo de Qt dentro de ms milisegundos (miqt no tiene QTimer::singleShot).
func After(ms int, fn func()) {
	timer := qt.NewQTimer()
	timer.SetSingleShot(true)
	timer.OnTimeout(func() {
		fn()
		timer.DeleteLater()
	})
	timer.Start(ms)
}
