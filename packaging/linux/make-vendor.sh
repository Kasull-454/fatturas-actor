#!/bin/sh
# Fa l'archivio dei moduli Go con cui lo spec compila offline:
#   sh packaging/linux/make-vendor.sh [VERSIONE]
# → fatturas-actor-VERSIONE-vendor.tar.xz, da allegare alla release vVERSIONE.
set -eu
root="$(cd "$(dirname "$0")/../.." && pwd)"
version="${1:-$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$root/mygo.json")}"
out="$root/dist/fatturas-actor-$version-vendor.tar.xz"
mkdir -p "$root/dist"
cd "$root"
rm -rf vendor
go mod vendor
tar --sort=name --owner=0 --group=0 --numeric-owner --mtime=@0 -cJf "$out" vendor
rm -rf vendor
echo "$out"
