//go:build windows

package winlook

import (
	"embed"
	"log"
	"os"
	"path/filepath"
)

//go:embed all:snapshot
var snapshot embed.FS

// Apply estrae la copia delle impostazioni e la fa leggere a libchiyuki.
// Va chiamata per prima cosa nel main.
func Apply() {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		var err error
		if base, err = os.UserCacheDir(); err != nil {
			return
		}
	}
	dir, err := extract(sub(snapshot), filepath.Join(base, "fatturas-actor", "look"))
	if err != nil {
		log.Printf("fatturas: aspetto di Plasma non disponibile: %v", err)
		return
	}
	for k, v := range env(dir) {
		os.Setenv(k, v)
	}
}
