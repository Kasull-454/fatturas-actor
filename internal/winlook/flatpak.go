package winlook

import (
	"os"
	"path/filepath"
	"strings"
)

// InFlatpak dice se l'app gira nel sandbox di Flatpak.
var InFlatpak = os.Getenv("FLATPAK_ID") != ""

// Flatpak, nel sandbox, punta le cartelle a quelle dell'utente, come
// nell'installazione nativa: le impostazioni in ~/.config/fatturas-actor
// (le stesse), e quello che libchiyuki legge di KDE (kdeglobals, kwinrc,
// chiyukiappsrc, gli schemi colore, i temi di icone, anche quelli del
// sistema in /run/host). Il manifesto dà l'accesso alla home e, in sola
// lettura, al sistema. Fuori da Flatpak non fa niente.
func Flatpak() {
	if !InFlatpak {
		return
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return
	}
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	os.Setenv("XDG_DATA_HOME", filepath.Join(h, ".local", "share"))
	// i temi di icone e gli schemi colore: quelli del sandbox, poi quelli
	// del sistema e delle esportazioni di Flatpak
	dirs := []string{os.Getenv("XDG_DATA_DIRS"), "/run/host/usr/local/share", "/run/host/usr/share",
		"/var/lib/flatpak/exports/share", filepath.Join(h, ".local", "share", "flatpak", "exports", "share")}
	os.Setenv("XDG_DATA_DIRS", strings.Trim(strings.Join(dirs, ":"), ":"))
	// le impostazioni di sistema di KDE (/etc/xdg dell'host) sotto quelle
	// del sandbox
	os.Setenv("XDG_CONFIG_DIRS", strings.Trim(os.Getenv("XDG_CONFIG_DIRS")+":/run/host/etc/xdg", ":"))
}
