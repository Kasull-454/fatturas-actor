#!/usr/bin/env bash
# Compila la versione Windows (amd64) da Linux, senza cgo, con lo strumento di MyGO:
# l'eseguibile con icona e manifest, lo zip portatile, e l'installer se c'è NSIS (makensis, anche in un distrobox).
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
# L'installer lo fa NSIS (makensis). Su un Fedora atomico, dove non si installa sul sistema, va bene un distrobox
# (FATTURAS_NSIS_BOX, di solito my-distrobox) con dentro mingw32-nsis e Go: la home è la stessa, quindi la build
# di MyGO gira là, nella stessa cartella. (Un makensis finto qui che chiamasse quello del distrobox non va: MyGO
# lo lancia in un ambiente dove distrobox non c'è.)
box="${FATTURAS_NSIS_BOX:-my-distrobox}"
build=(go run github.com/egoist/mygo/cmd/mygo build -platform windows/amd64)
if command -v makensis >/dev/null; then
	"${build[@]}"
elif command -v distrobox >/dev/null && distrobox enter "$box" -- sh -c 'command -v makensis && command -v go' >/dev/null 2>&1; then
	echo "makensis e Go: quelli del distrobox $box"
	distrobox enter "$box" -- sh -c "cd $(printf %q "$root") && $(printf '%q ' "${build[@]}")"
else
	echo "Nota: senza makensis niente installer, solo l'eseguibile e lo zip. Per averlo:"
	echo "  distrobox enter $box -- sudo dnf install -y mingw32-nsis golang"
	"${build[@]}"
fi
version="$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' mygo.json)"
zip="dist/fatturas-actor-$version-windows-amd64.zip"
rm -f "$zip"
(cd dist/windows-amd64 && zip -q "../$(basename "$zip")" "Fattura's Actor.exe")
echo "Fatto: dist/windows-amd64/ e $zip"
ls dist/*setup*.exe dist/windows-amd64/*setup*.exe 2>/dev/null | sed 's/^/Installer: /' || true
