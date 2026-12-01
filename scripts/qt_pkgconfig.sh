#!/bin/sh
# Genera archivos .pc para el Qt oficial de macOS (frameworks, sin pkg-config), que miqt necesita
# (`#cgo pkg-config: Qt6Widgets`). Uso:  eval "$(scripts/qt_pkgconfig.sh ~/Qt/6.11.3/macos)"
set -eu
QT="${1:-${QT_DIR:-$HOME/Qt/6.8.3/macos}}"
[ -d "$QT/lib/QtCore.framework" ] || { echo "No encuentro Qt en $QT" >&2; exit 1; }
OUT="$(cd "$(dirname "$0")/.." && pwd)/.build/pkg_config"
mkdir -p "$OUT"
VERSION="$(basename "$(dirname "$QT")")"

module() { # module <Nombre> <Requires>
    cat > "$OUT/Qt6$1.pc" <<EOF
prefix=$QT
Name: Qt6$1
Description: Qt $1 (framework)
Version: $VERSION
Requires: $2
Cflags: -F\${prefix}/lib -I\${prefix}/lib/Qt$1.framework/Headers
Libs: -F\${prefix}/lib -framework Qt$1 -Wl,-rpath,\${prefix}/lib
EOF
}
module Core ""
module Gui "Qt6Core"
module Widgets "Qt6Gui"
module Network "Qt6Core"
module Pdf "Qt6Gui Qt6Network"            # módulo opcional: aqt install-qt … -m qtpdf
module PdfWidgets "Qt6Pdf Qt6Widgets"
echo "export PKG_CONFIG_PATH=\"$OUT\${PKG_CONFIG_PATH:+:\$PKG_CONFIG_PATH}\""
