package winlook

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Kasull-454/libchiyuki/kde"
)

// La copia, estratta e letta da libchiyuki come farebbe su Windows, dà
// l'aspetto di Plasma, senza "tieni sopra".
func TestSnapshot(t *testing.T) {
	snap := os.DirFS("snapshot")
	if _, err := os.Stat("snapshot/config/kdeglobals"); err != nil {
		t.Skip("niente copia: go run ./cmd/fatturas-snapshot")
	}
	dir, err := extract(snap, filepath.Join(t.TempDir(), "look"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := extract(snap, dir); err != nil { // la seconda volta non riscrive
		t.Fatal(err)
	}
	for k, v := range env(dir) {
		t.Setenv(k, v)
	}
	t.Setenv("HOME", t.TempDir())
	kde.Refresh()
	s := kde.Read()
	if !s.Plasma || s.ColorScheme == "" {
		t.Fatalf("impostazioni: %+v", s)
	}
	if p := kde.LookupIcon(s.IconTheme, []string{"window-close-symbolic", "window-close"}, 16, 1); !strings.HasPrefix(p, dir) {
		t.Errorf("icona dal tema copiato: %q", p)
	}
	if pr := s.Prefs("fatturas-actor"); !pr.Hides(kde.KeepAbove) || pr.Hides(kde.Close) {
		t.Error("su Windows \"tieni sopra\" va nascosto, il resto no")
	}
	t.Logf("schema %s, stile %s, icone %s, pulsanti %s", s.ColorScheme, s.WidgetStyle, s.IconTheme, s.Layout)
}

func TestDialoghi(t *testing.T) {
	t.Setenv("GTK_USE_PORTAL", "0")
	Dialoghi()
	if v := os.Getenv("GTK_USE_PORTAL"); v != "0" {
		t.Errorf("scelta dell'utente cambiata: %q", v)
	}
	os.Unsetenv("GTK_USE_PORTAL")
	Dialoghi()
	want := ""
	if runtime.GOOS == "linux" {
		want = "1"
	}
	if v := os.Getenv("GTK_USE_PORTAL"); v != want {
		t.Errorf("GTK_USE_PORTAL=%q", v)
	}
}

func TestScelte(t *testing.T) {
	f := filepath.Join(t.TempDir(), "chiyukiappsrc")
	os.WriteFile(f, []byte("[General]\nColorScheme=nord\n\n[App][fatturas-actor]\nHiddenButtons=F\nTransparency=opaque\n"), 0o644)
	got := scelte(f)
	if got[[2]string{"General", "ColorScheme"}] != "nord" || got[[2]string{"App][fatturas-actor", "Transparency"}] != "opaque" || len(got) != 2 {
		t.Fatalf("%v", got)
	}
}
