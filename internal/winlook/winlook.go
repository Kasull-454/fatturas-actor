// Package winlook dà alla versione Windows l'aspetto che l'app ha sul PC
// di Omar sotto KDE Plasma: schema colori, accento, stile kiriGO, tema di
// icone e disposizione dei pulsanti della finestra (meno "tieni sopra").
//
// libchiyuki legge le impostazioni dai file KConfig e i temi di icone dalle
// cartelle XDG. Su Windows quei file non ci sono: la cartella snapshot/ ne
// è una copia, fatta su Linux con
//
//	go run ./cmd/fatturas-snapshot
//
// e incorporata nell'eseguibile Windows. Apply la estrae in
// %LOCALAPPDATA%\fatturas-actor\look e punta lì le variabili XDG, prima che
// libchiyuki legga qualcosa.
package winlook

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Dir è la cartella della copia dentro il modulo, per lo strumento che la
// fa.
const Dir = "internal/winlook/snapshot"

// HiddenButtons sono i pulsanti che la versione Windows non ha: "tieni
// sopra" (F), che lì farebbe solo GTK.
const HiddenButtons = "F"

// extract scrive i file di snap in dst, se non ci sono già uguali, e dà la
// cartella.
func extract(snap fs.FS, dst string) (string, error) {
	var names []string
	fs.WalkDir(snap, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, p)
		}
		return nil
	})
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		b, _ := fs.ReadFile(snap, n)
		h.Write([]byte(n))
		h.Write(b)
	}
	sum := hex.EncodeToString(h.Sum(nil))[:16]
	if b, err := os.ReadFile(filepath.Join(dst, ".stamp")); err == nil && string(b) == sum {
		return dst, nil
	}
	os.RemoveAll(dst)
	for _, n := range names {
		b, err := fs.ReadFile(snap, n)
		if err != nil {
			return "", err
		}
		out := filepath.Join(dst, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(out, b, 0o644); err != nil {
			return "", err
		}
	}
	return dst, os.WriteFile(filepath.Join(dst, ".stamp"), []byte(sum), 0o644)
}

// tenute sono le scelte di chiyukiappsrc che l'utente fa nell'app (schema
// colori e trasparenza, con kde.WritePref): una copia nuova non le perde.
var tenute = []string{"ColorScheme", "Transparency"}

// scelte legge da un chiyukiappsrc le chiavi tenute, per gruppo come
// kde.WritePref lo vuole ("General", "App][id").
func scelte(file string) map[[2]string]string {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	out := map[[2]string]string{}
	group := ""
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			group = l[1 : len(l)-1]
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok || group == "" {
			continue
		}
		for _, t := range tenute {
			if strings.TrimSpace(k) == t {
				out[[2]string{group, t}] = strings.TrimSpace(v)
			}
		}
	}
	return out
}

// env sono le variabili che fanno leggere a libchiyuki la copia in dir.
func env(dir string) map[string]string {
	none := filepath.Join(dir, "none")
	return map[string]string{
		"XDG_CONFIG_HOME":     filepath.Join(dir, "config"),
		"XDG_CONFIG_DIRS":     none,
		"XDG_DATA_HOME":       filepath.Join(dir, "data"),
		"XDG_DATA_DIRS":       none,
		"XDG_CURRENT_DESKTOP": "KDE",
	}
}

// sub è la sottocartella snapshot di un embed.FS.
func sub(f fs.FS) fs.FS {
	s, err := fs.Sub(f, path.Base(Dir))
	if err != nil {
		return f
	}
	return s
}
