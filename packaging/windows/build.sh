#!/usr/bin/env bash
# Compila la versione Windows (amd64) da Linux, senza cgo, con lo strumento di MyGO:
# l'eseguibile con icona e manifest, e l'installer se c'è NSIS (makensis).
#
#   packaging/windows/build.sh            # usa la copia dell'aspetto già nel repo
#   packaging/windows/build.sh --snapshot # prima la rifà da questo Plasma
#
# L'aspetto (schema colori, accento, stile, icone, pulsanti) è quello di
# internal/winlook/snapshot, che l'eseguibile incorpora.
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"
if [ "${1:-}" = "--snapshot" ]; then
	go run ./cmd/fatturas-snapshot
fi
if [ ! -f internal/winlook/snapshot/config/kdeglobals ]; then
	echo "Manca la copia dell'aspetto: lancia prima, sotto Plasma, go run ./cmd/fatturas-snapshot" >&2
	exit 1
fi
command -v makensis >/dev/null || echo "Nota: senza makensis (pacchetto mingw32-nsis) niente installer, solo l'eseguibile."
go run github.com/egoist/mygo/cmd/mygo build -platform windows/amd64
version="$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' mygo.json)"
zip="dist/fatturas-actor-$version-windows-amd64.zip"
rm -f "$zip"
(cd dist/windows-amd64 && zip -q -r "../$(basename "$zip")" .)
echo "Fatto: dist/windows-amd64/ e $zip"
