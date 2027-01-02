package ui

import (
	"github.com/Kasull-454/libchiyuki/kde"

	"github.com/Kasull-454/fatturas-actor/internal/settings"
)

// La scelta dello schema colori e della trasparenza per quest'app sola
// sta, come per tutte le app Chiyuki, in chiyukiappsrc ([App][fatturas-
// actor]): la scrive la sezione Aspetto di kiriGO (o Chiyuki MakeUp), e
// qui solo migraPrefs, una volta. L'app non la tiene nel suo stato.
const appGroup = "App][" + settings.AppID

// Le chiavi di chiyukiappsrc.
const (
	keySchema      = "ColorScheme"
	keyTrasparenza = "Transparency"
)

// appPref è il valore di una chiave nel gruppo dell'app ("" se non c'è).
func appPref(key string) (string, bool) {
	return kde.ReadConfig(kde.PrefsFile).Get(appGroup, key)
}

// migraPrefs porta in chiyukiappsrc, una volta, lo schema e la trasparenza
// che lo stato dell'app teneva (o le scelte di partenza, Brezza e opaca):
// solo dove il gruppo dell'app non ha già la chiave. Poi lo stato non li
// ha più.
func (u *UI) migraPrefs() {
	changed := false
	for _, m := range []struct {
		key string
		v   *string
	}{{keySchema, &u.Stato.Schema}, {keyTrasparenza, &u.Stato.Trasparenza}} {
		if *m.v == "" {
			continue
		}
		if _, ok := appPref(m.key); !ok {
			if err := kde.WritePref(appGroup, m.key, *m.v); err != nil {
				u.setStatus("Preferenza non portata in chiyukiappsrc: "+err.Error(), true)
				continue
			}
		}
		*m.v = ""
		changed = true
	}
	if changed {
		u.saveStato()
	}
}
