package qt_async

import (
	"errors"
	"os"
	"runtime"
	"testing"
	"time"

	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
)

func init() { runtime.LockOSThread() } // Qt debe vivir en el hilo principal

// TestMain corre Qt sin pantalla en el hilo principal; las pruebas le mandan trabajo con mainthread.
func TestMain(m *testing.M) {
	os.Setenv("QT_QPA_PLATFORM", "offscreen")
	qt.NewQApplication(os.Args)
	code := 0
	go func() {
		code = m.Run()
		mainthread.Start(qt.QCoreApplication_Exit)
	}()
	qt.QApplication_Exec()
	os.Exit(code)
}

func onUI(fn func()) { mainthread.Wait(fn) }

func await[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("no llegó a tiempo")
	}
	var zero T
	return zero
}

func TestRunDeliversOnTheQtThread(t *testing.T) {
	var b Background
	got := make(chan string, 1)
	Run(&b, func() (string, error) { return "hecho", nil }, func(v string) {
		if !mainthreadCheck() {
			v = "fuera del hilo de Qt"
		}
		got <- v
	}, nil)
	if v := await(t, got); v != "hecho" {
		t.Errorf("resultado: %q", v)
	}
	failed := make(chan error, 1)
	Run(&b, func() (int, error) { return 0, errors.New("mal") }, nil, func(err error) { failed <- err })
	if err := await(t, failed); err == nil || err.Error() != "mal" {
		t.Errorf("error: %v", err)
	}
}

// mainthreadCheck dice si corre en el hilo de la QApplication.
func mainthreadCheck() bool {
	return qt.QThread_CurrentThread().UnsafePointer() == qt.QCoreApplication_Instance().Thread().UnsafePointer()
}

func TestRunBusyDisablesTheButtonUntilDone(t *testing.T) {
	var b Background
	var button *qt.QPushButton
	onUI(func() { button = qt.NewQPushButton3("Imprimir") })
	release, done := make(chan struct{}), make(chan struct{}, 1)
	onUI(func() {
		RunBusy(&b, button, "Enviando...", func() (int, error) { <-release; return 1, nil }, func(int) { done <- struct{}{} }, nil)
		if button.IsEnabled() || button.Text() != "Enviando..." {
			t.Errorf("ocupado: habilitado %v, texto %q", button.IsEnabled(), button.Text())
		}
	})
	close(release)
	await(t, done)
	onUI(func() {
		if !button.IsEnabled() || button.Text() != "Imprimir" {
			t.Errorf("al terminar: habilitado %v, texto %q", button.IsEnabled(), button.Text())
		}
	})
}

// Después de Stop (la ventana se cerró) los resultados se descartan.
func TestStopDropsLateResults(t *testing.T) {
	var b Background
	release := make(chan struct{})
	called := make(chan struct{}, 1)
	Run(&b, func() (int, error) { <-release; return 1, nil }, func(int) { called <- struct{}{} }, nil)
	b.Stop()
	close(release)
	onUI(func() {}) // una vuelta del bucle de Qt para que llegue lo pendiente
	time.Sleep(50 * time.Millisecond)
	onUI(func() {})
	select {
	case <-called:
		t.Error("entregó un resultado después de Stop")
	default:
	}
}

func TestAfterRunsLaterOnTheQtThread(t *testing.T) {
	fired := make(chan bool, 1)
	start := time.Now()
	onUI(func() { After(50, func() { fired <- mainthreadCheck() }) })
	if onQt := await(t, fired); !onQt {
		t.Error("After corrió fuera del hilo de Qt")
	}
	if elapsed := time.Since(start); elapsed < 40*time.Millisecond {
		t.Errorf("corrió a los %v", elapsed)
	}
}
