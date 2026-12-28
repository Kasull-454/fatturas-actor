//go:build windows

package winlook

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/Kasull-454/libchiyuki/kde"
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
	dst := filepath.Join(base, "fatturas-actor", "look")
	old := scelte(filepath.Join(dst, "config", kde.PrefsFile)) // prima che una copia nuova le cancelli
	dir, err := extract(sub(snapshot), dst)
	if err != nil {
		log.Printf("fatturas: aspetto di Plasma non disponibile: %v", err)
		return
	}
	for k, v := range env(dir) {
		os.Setenv(k, v)
	}
	kde.Refresh()
	for gk, v := range old {
		if got, _ := kde.ReadConfig(kde.PrefsFile).Get(gk[0], gk[1]); got != v {
			kde.WritePref(gk[0], gk[1], v)
		}
	}
}
