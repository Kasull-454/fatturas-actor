// Command fatturas-snapshot copia l'aspetto di KDE Plasma di questo PC
// (schema colori, accento, stile, decorazione, disposizione dei pulsanti e
// le icone che l'app usa) in internal/winlook/snapshot, che la versione
// Windows incorpora. Si lancia dalla cartella del modulo, sotto Plasma:
//
//	go run ./cmd/fatturas-snapshot
//
// Con -icone aggiunge alla copia che c'è solo le icone che mancano (dopo
// che l'app ne usa di nuove), dallo stesso tema, senza toccare il resto:
//
//	go run ./cmd/fatturas-snapshot -icone
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Kasull-454/libchiyuki/kde"

	"github.com/Kasull-454/fatturas-actor/internal/icone"
	"github.com/Kasull-454/fatturas-actor/internal/settings"
	"github.com/Kasull-454/fatturas-actor/internal/winlook"
)

// I file di configurazione da copiare, e i gruppi che servono (nil: tutto
// il file). Di kdeglobals e kwinrc si prende solo l'aspetto: niente
// cartelle recenti, regole delle finestre, scorciatoie.
var files = []struct {
	name   string
	groups func(string) bool
}{
	{"kdeglobals", func(g string) bool {
		return g == "General" || g == "KDE" || g == "Icons" || g == "WM" || strings.HasPrefix(g, "Colors:") || strings.HasPrefix(g, "ColorEffects:")
	}},
	{"kwinrc", func(g string) bool { return g == "org.kde.kdecoration2" }},
	{"kdecoration_mygoterialrc", nil},
	{"darklyrc", nil},
	{"breezengrc", nil},
	{kde.PrefsFile, nil},
}

func main() {
	if !kde.IsPlasma() {
		log.Fatal("va lanciato sotto KDE Plasma: copia le sue impostazioni")
	}
	if _, err := os.Stat("go.mod"); err != nil {
		log.Fatal("va lanciato dalla cartella del modulo (dove c'è go.mod)")
	}
	out := winlook.Dir
	if len(os.Args) > 1 && os.Args[1] == "-icone" {
		themes, err := os.ReadDir(filepath.Join(out, "data", "icons"))
		if err != nil || len(themes) != 1 {
			log.Fatal("nessuna copia con un tema di icone in ", out, ": lancialo senza -icone")
		}
		theme := themes[0].Name()
		n := copyIcons(theme, filepath.Join(out, "data", "icons", theme), true)
		fmt.Printf("aggiunte %d icone a %s\n", n, theme)
		return
	}
	if err := os.RemoveAll(out); err != nil {
		log.Fatal(err)
	}
	cfg := filepath.Join(out, "config")
	must(os.MkdirAll(cfg, 0o755))
	home, _ := os.UserConfigDir()
	for _, f := range files {
		src := filepath.Join(home, f.name)
		data, err := os.ReadFile(src)
		if os.IsNotExist(err) {
			continue
		}
		must(err)
		text := string(data)
		if f.groups != nil {
			text = filterGroups(text, f.groups)
		}
		if f.name == kde.PrefsFile {
			continue // si riscrive sotto, con i pulsanti nascosti
		}
		must(os.WriteFile(filepath.Join(cfg, f.name), []byte(text), 0o644))
		fmt.Println("copiato", f.name)
	}
	// chiyukiappsrc: le preferenze Chiyuki dell'utente, e per quest'app su
	// Windows niente "tieni sopra".
	prefs := ""
	if data, err := os.ReadFile(filepath.Join(home, kde.PrefsFile)); err == nil {
		prefs = string(data) + "\n"
	}
	prefs += fmt.Sprintf("[App][%s]\nHiddenButtons=%s\n", settings.AppID, winlook.HiddenButtons)
	must(os.WriteFile(filepath.Join(cfg, kde.PrefsFile), []byte(prefs), 0o644))

	s := kde.Read()
	theme := s.IconTheme
	fmt.Printf("schema %s, stile %s, icone %s, pulsanti %s\n", s.ColorScheme, s.WidgetStyle, theme, s.Layout)

	dst := filepath.Join(out, "data", "icons", theme)
	n := copyIcons(theme, dst, false)
	var idx strings.Builder
	fmt.Fprintf(&idx, "[Icon Theme]\nName=%s\nComment=Copia per Fattura's Actor\n", theme)
	var dirs []string
	for _, size := range sizes {
		dirs = append(dirs, fmt.Sprint(size))
	}
	fmt.Fprintf(&idx, "Directories=%s\n\n", strings.Join(dirs, ","))
	for _, size := range sizes {
		fmt.Fprintf(&idx, "[%d]\nSize=%d\nType=Fixed\n\n", size, size)
	}
	must(os.MkdirAll(dst, 0o755))
	must(os.WriteFile(filepath.Join(dst, "index.theme"), []byte(idx.String()), 0o644))
	fmt.Printf("copiate %d icone in %s\n", n, dst)
}

// sizes sono le misure delle icone copiate.
var sizes = []int{16, 22, 24, 32, 48}

// copyIcons copia in dst, per ogni nome e misura, il file che il tema
// sceglie qui; con missing solo quelli che in dst non ci sono.
func copyIcons(theme, dst string, missing bool) int {
	n := 0
	for _, name := range icone.Tutte() {
		for _, size := range sizes {
			d := filepath.Join(dst, fmt.Sprint(size))
			out := filepath.Join(d, name+".svg")
			if _, err := os.Stat(out); missing && err == nil {
				continue
			}
			p := kde.LookupIcon(theme, []string{name}, size, 1)
			if p == "" {
				continue
			}
			data, err := os.ReadFile(p)
			must(err)
			must(os.MkdirAll(d, 0o755))
			must(os.WriteFile(out, data, 0o644))
			n++
		}
	}
	return n
}

// filterGroups tiene di un file KConfig solo i gruppi scelti.
func filterGroups(text string, keep func(string) bool) string {
	var b strings.Builder
	on := false
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var kept []string
	for sc.Scan() {
		line := sc.Text()
		if t := strings.TrimSpace(line); strings.HasPrefix(t, "[") {
			g := strings.TrimSuffix(strings.TrimPrefix(t, "["), "]")
			g = strings.TrimSuffix(g, "][$i")
			on = keep(g)
			if on {
				kept = append(kept, g)
				b.WriteString("\n")
			}
		}
		// niente programmi né percorsi dell'utente (il terminale preferito):
		// solo l'aspetto
		if on && !strings.HasPrefix(strings.TrimSpace(line), "Terminal") {
			b.WriteString(line + "\n")
		}
	}
	sort.Strings(kept)
	return strings.TrimLeft(b.String(), "\n")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
