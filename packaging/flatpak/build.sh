#!/usr/bin/env bash
# Fa il Flatpak di Fattura's Actor: dist/fatturas-actor-VERSIONE.flatpak, un pacchetto che si installa con
# flatpak install --user. Servono flatpak-builder e, da Flathub, org.kde.Sdk 6.11 e
# org.freedesktop.Sdk.Extension.golang (li scarica da sé, con --install-deps-from).
#
#   packaging/flatpak/build.sh            # il pacchetto
#   packaging/flatpak/build.sh --install  # e lo installa per l'utente
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
id=dev.moissanite.fatturasactor
version="$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$root/mygo.json")"
work="${XDG_CACHE_HOME:-$HOME/.cache}/fatturas-actor-flatpak"
mkdir -p "$work" "$root/dist"
cd "$root"
flatpak-builder --user --install-deps-from=flathub --force-clean --disable-rofiles-fuse \
	--state-dir="$work/state" --repo="$work/repo" "$work/build" "$here/$id.yml"
out="$root/dist/fatturas-actor-$version.flatpak"
flatpak build-bundle --runtime-repo=https://dl.flathub.org/repo/flathub.flatpakrepo "$work/repo" "$out" "$id"
echo "Fatto: $out"
if [ "${1:-}" = "--install" ]; then
	flatpak install --user -y --reinstall "$out"
	echo "Installato: flatpak run $id"
fi
