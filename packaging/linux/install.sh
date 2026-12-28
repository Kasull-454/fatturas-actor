#!/usr/bin/env bash
# Installa Fattura's Actor per l'utente: il comando fatturas, il launcher del menu e l'icona.
#
#   packaging/linux/install.sh               # in ~/.local
#   PREFIX=/usr/local packaging/linux/install.sh
#   packaging/linux/install.sh --uninstall
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
prefix="${PREFIX:-$HOME/.local}"
bin="$prefix/bin/fatturas"
desktop="$prefix/share/applications/fatturas-actor.desktop"
icons="$prefix/share/icons/hicolor"
sizes=(16 22 24 32 48 64 128 256 512)

refresh() {
	command -v update-desktop-database >/dev/null && update-desktop-database -q "$prefix/share/applications" || true
	command -v gtk-update-icon-cache >/dev/null && [ -f "$icons/index.theme" ] && gtk-update-icon-cache -q -t "$icons" || true
	command -v kbuildsycoca6 >/dev/null && kbuildsycoca6 >/dev/null 2>&1 || true
}

if [ "${1:-}" = "--uninstall" ]; then
	rm -f "$bin" "$desktop" "$icons/scalable/apps/fatturas-actor.svg"
	for n in "${sizes[@]}"; do rm -f "$icons/${n}x${n}/apps/fatturas-actor.png"; done
	refresh
	echo "Rimosso Fattura's Actor da $prefix (impostazioni e proforma restano in ~/.config/fatturas-actor)"
	exit 0
fi

echo "Compilo in $bin"
mkdir -p "$(dirname "$bin")"
(cd "$root" && go build -trimpath -ldflags "-s -w" -o "$bin" ./cmd/fatturas)

echo "Launcher in $desktop"
mkdir -p "$(dirname "$desktop")"
# Exec con il percorso completo: il menu lo trova anche se $prefix/bin non è nel PATH della sessione.
sed "s|^Exec=fatturas|Exec=$bin|" "$here/fatturas-actor.desktop" >"$desktop"
command -v desktop-file-validate >/dev/null && desktop-file-validate "$desktop" || true

echo "Icone in $icons"
mkdir -p "$icons/scalable/apps"
cp "$root/assets/fatturas-actor.svg" "$icons/scalable/apps/fatturas-actor.svg"
for n in "${sizes[@]}"; do
	dir="$icons/${n}x${n}/apps"
	mkdir -p "$dir"
	if command -v magick >/dev/null; then
		magick -background none -density 192 "$root/assets/fatturas-actor.svg" -resize "${n}x${n}" "$dir/fatturas-actor.png"
	else
		cp "$root/assets/fatturas-actor-256.png" "$dir/fatturas-actor.png"
	fi
done

refresh
echo "Fatto: Fattura's Actor è nel menu (Ufficio), e da terminale: fatturas"
