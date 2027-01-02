package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/archivio"
	"github.com/Kasull-454/fatturas-actor/internal/proforma"
	"github.com/Kasull-454/fatturas-actor/internal/settings"
)

const testArchive = "../../testdata/archivio"

func testUI(t *testing.T) *UI {
	t.Helper()
	if os.Getenv("SNAP_KDE") == "" {
		// i pulsanti nella disposizione Chiyuki, qualunque sia il desktop
		t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	}
	isolaPrefs(t)
	dir := t.TempDir()
	st := &settings.Store{Dir: dir}
	abs, _ := filepath.Abs(testArchive)
	s := settings.Default()
	s.Cartella = abs
	s.Azienda.RegimeFiscale = "RF19"
	if err := st.Save(s); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveStato(settings.Stato{}); err != nil { // le fatture di prova, non la dimostrazione
		t.Fatal(err)
	}
	u := New(st)
	u.Now = func() time.Time { return time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local) }
	u.anno = 2026
	u.Sync = true
	u.Reload()
	return u
}

func frames(tt *ui.Tester, n int) {
	for range n {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
}

func TestFatturato(t *testing.T) {
	u := testUI(t)
	tt := ui.NewTester(u.View, 1300, 900)
	frames(tt, 3)
	for _, want := range []string{"Fatturato 2026", "Soglia del regime forfettario", "Per mese", "Clienti", "Alfa S.r.l."} {
		if !tt.HasText(want) {
			t.Errorf("manca %q: %v", want, tt.Texts())
		}
	}
	f := u.Archivio().Fatturato(2026, u.fino())
	if !tt.HasText(euro(f.Totali.Imponibile)) {
		t.Errorf("manca il fatturato %s", euro(f.Totali.Imponibile))
	}
}

func TestFattureEPDF(t *testing.T) {
	u := testUI(t)
	out := t.TempDir()
	u.S.CartellaPDF = out
	u.open("fatture")
	tt := ui.NewTester(u.View, 1300, 900)
	frames(tt, 2)
	if !tt.HasText("Beta Studio Associato") {
		t.Fatalf("elenco: %v", tt.Texts())
	}
	u.allPDF()
	frames(tt, 2)
	pdfs, _ := filepath.Glob(filepath.Join(out, "*.pdf"))
	var emesse int
	for _, d := range u.Archivio().Docs {
		if d.Dir == archivio.Emessa {
			emesse++
		}
	}
	if len(pdfs) != emesse {
		t.Errorf("%d PDF, voglio %d (le emesse): %s", len(pdfs), emesse, u.status)
	}
	if !strings.Contains(u.status, "Creati") {
		t.Errorf("stato %q", u.status)
	}
}

func TestProforma(t *testing.T) {
	u := testUI(t)
	var alfa *archivio.Doc
	for _, d := range u.Archivio().Docs {
		if d.Cess.Nome == "Alfa S.r.l." {
			alfa = d
			break
		}
	}
	u.newProforma(alfa)
	if u.edit.p.Cliente.Denominazione != "Alfa S.r.l." || u.edit.p.Numero != "PF 1/2026" {
		t.Fatalf("proforma %+v", u.edit.p)
	}
	tt := ui.NewTester(u.View, 1300, 2000)
	frames(tt, 2)
	if err := tt.Click("Salva"); err != nil {
		t.Fatal(err)
	}
	frames(tt, 2)
	if len(u.pfs) != 1 || u.S.ProssimoProforma["2026"] != 2 {
		t.Errorf("salvati %d, prossimo %d", len(u.pfs), u.S.ProssimoProforma["2026"])
	}
	u.S.CartellaProformaPDF = t.TempDir()
	out, err := u.proformaPDF()
	if err != nil || !exists(out) {
		t.Errorf("PDF %q: %v", out, err)
	}
}

// isolaPrefs fa leggere e scrivere a libchiyuki un chiyukiappsrc di prova,
// non quello dell'utente.
func isolaPrefs(t *testing.T) {
	t.Helper()
	if os.Getenv("SNAP_KDE") != "" {
		// le schermate con l'aspetto di Plasma: kdeglobals e il resto dalla
		// ~/.config vera, in sola lettura sotto quella di prova
		if home, err := os.UserConfigDir(); err == nil {
			t.Setenv("XDG_CONFIG_DIRS", home+":"+os.Getenv("XDG_CONFIG_DIRS"))
		}
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	kde.Refresh()
	t.Cleanup(kde.Refresh)
}

// prefsFile è il chiyukiappsrc di prova.
func prefsFile() string {
	b, _ := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), kde.PrefsFile))
	return string(b)
}

// sezione è una sezione delle impostazioni com'è nella finestra di kiriGO.
func sezione(u *UI, key string) func(*ui.Context) {
	k := &kirigo.App{AppID: settings.AppID}
	for _, s := range u.App.Settings.Sections {
		if s.Key == key {
			k.Pages.Push(&kirigo.Page{Key: key, Title: s.Title, Content: s.Content})
		}
	}
	return k.View
}

// demoUI è la finestra al primo avvio: la modalità di dimostrazione.
func demoUI(t *testing.T) *UI {
	t.Helper()
	if os.Getenv("SNAP_KDE") == "" {
		t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	}
	isolaPrefs(t)
	u := New(&settings.Store{Dir: t.TempDir()})
	// una data fissa, come testUI: i dati di dimostrazione arrivano fino a
	// oggi, e nei primi giorni dell'anno non c'è ancora una ricevuta
	// dell'anno in corso (niente «Fornitori»)
	u.Now = func() time.Time { return time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local) }
	u.anno, u.ricev.anno = 2026, 2026
	if err := os.RemoveAll(u.Real.DemoDir()); err != nil { // rifatta da capo con quella data
		t.Fatal(err)
	}
	u.activate()
	u.Sync = true
	u.Reload()
	return u
}

func TestDemo(t *testing.T) {
	u := demoUI(t)
	// al primo avvio: Brezza e opaca
	if s := kde.Current(); s.ColorScheme != "Breeze" || s.Transparency != kde.TransparencyOpaque {
		t.Errorf("predefiniti: schema %q, trasparenza %v", s.ColorScheme, s.Transparency)
	}
	if !u.Stato.Demo || !u.demoOn || u.Store == u.Real {
		t.Fatalf("niente dimostrazione: %+v", u.Stato)
	}
	tt := ui.NewTester(u.View, 1300, 900)
	frames(tt, 3)
	for _, want := range []string{"Modalità di dimostrazione", "Chiudi", "Chiudi e disattiva la modalità dimostrazione"} {
		if !tt.HasText(want) {
			t.Errorf("manca %q", want)
		}
	}
	if tt.HasText("Non mostrarlo più") {
		t.Error("c'è ancora Non mostrarlo più")
	}
	if err := tt.Click("Chiudi"); err != nil {
		t.Fatal(err)
	}
	frames(tt, 2)
	if u.demoOn || !u.Stato.Demo {
		t.Fatal("Chiudi")
	}
	if a := u.Archivio(); a == nil || len(a.Docs) < 50 || len(u.pfs) != 3 || !tt.HasText("Bottega Prova S.n.c.") {
		t.Fatalf("dati di dimostrazione: %v", tt.Texts())
	}
	// le impostazioni: la voce di kiriGO in fondo alla barra, e Generale
	// con quelle della dimostrazione
	if !tt.HasText("Impostazioni & info") {
		t.Fatalf("niente Impostazioni & info: %v", tt.Texts())
	}
	st := ui.NewTester(sezione(u, "generale"), 1000, 1000)
	frames(st, 2)
	if !st.HasText("Modalità di dimostrazione") || u.draft.Azienda.Denominazione != "Laura Bianchi" {
		t.Fatalf("impostazioni: %v", st.Texts())
	}
	// disattivata: le impostazioni vere, vuote; e resta disattivata
	u.setDemo(false)
	frames(tt, 2)
	if u.Store != u.Real || u.S.Cartella != "" || u.Archivio() != nil || len(u.pfs) != 0 {
		t.Fatalf("ancora la dimostrazione: %+v", u.S)
	}
	if s, _ := u.Real.LoadStato(); s.Demo {
		t.Fatal("stato non salvato")
	}
	// riattivata: di nuovo l'avviso
	u.setDemo(true)
	if !u.demoOn || u.Archivio() == nil {
		t.Fatal("riattivata")
	}
}

func TestDemoDisattiva(t *testing.T) {
	u := demoUI(t)
	tt := ui.NewTester(u.View, 1300, 900)
	frames(tt, 3)
	if err := tt.Click("Chiudi e disattiva la modalità dimostrazione"); err != nil {
		t.Fatal(err)
	}
	frames(tt, 2)
	if u.Stato.Demo || u.demoOn {
		t.Fatalf("%+v", u.Stato)
	}
	// poi la cartella da gestire
	if !u.folder.on || !tt.HasText("Quale cartella vuoi gestire?") {
		t.Fatalf("niente pop-up della cartella: %v", tt.Texts())
	}
	abs, _ := filepath.Abs(testArchive)
	u.folder.path = abs
	frames(tt, 1)
	if err := tt.Click("Usa questa cartella"); err != nil {
		t.Fatal(err)
	}
	frames(tt, 2)
	if u.folder.on || u.S.Cartella != abs || u.Archivio() == nil || len(u.Archivio().Docs) == 0 || u.section != "fatturato" {
		t.Fatalf("cartella %q", u.S.Cartella)
	}
	if s, _ := u.Real.Load(); s.Cartella != abs {
		t.Fatal("cartella non salvata")
	}
}

func TestFatturabile(t *testing.T) {
	u := testUI(t)
	a := u.Archivio()
	var fatt *archivio.Doc
	for _, d := range a.Docs {
		if d.Dir == archivio.Emessa && d.Segno() > 0 && d.Data.Year() == 2026 {
			fatt = d
			break
		}
	}
	// uno con la sua fattura (stesso cliente e imponibile, data prima), uno
	// segnato a mano, uno da fatturare
	u.newProforma(fatt)
	p1 := u.edit.p
	p1.ID, p1.Data = "a", fatt.Data.AddDate(0, 0, -5).Format("2006-01-02")
	p2 := &proforma.Proforma{ID: "b", Data: "2026-03-01", Fatturata: true,
		Righe: []proforma.Riga{{Descrizione: "x", Quantita: 1, Prezzo: 100}}}
	p3 := &proforma.Proforma{ID: "c", Data: "2026-12-01", Cliente: proforma.Cliente{Denominazione: "Nuovo"},
		Righe: []proforma.Riga{{Descrizione: "y", Quantita: 2, Prezzo: 250}}}
	if got := cents(p1.Calcola().Imponibile); got != fatt.Imponibile {
		t.Fatalf("imponibile %d, fattura %d", got, fatt.Imponibile)
	}
	fb := fatturabile([]*proforma.Proforma{p1, p2, p3}, a, 2026)
	if fb.Proforma != 3 || fb.Mancanti != 1 || fb.Importo != 500_00 || !fb.Fatturati["a"] || !fb.Fatturati["b"] {
		t.Fatalf("%+v", fb)
	}
	// prima della fattura il proforma non c'era: dopo, non vale
	p1.Data = fatt.Data.AddDate(0, 0, 1).Format("2006-01-02")
	if fb := fatturabile([]*proforma.Proforma{p1}, a, 2026); fb.Mancanti != 1 {
		t.Fatalf("dopo la fattura: %+v", fb)
	}

	u.pfs = []*proforma.Proforma{p2, p3}
	u.open("fatturato")
	tt := ui.NewTester(u.View, 1300, 900)
	frames(tt, 3)
	f := a.Fatturato(2026, u.fino())
	for _, want := range []string{"Ulteriore fatturabile", "€ 500,00", "1 fattura mancante", "Fatturato totale in pari: " + euro(f.Totali.Imponibile+500_00)} {
		if !tt.HasText(want) {
			t.Errorf("manca %q: %v", want, tt.Texts())
		}
	}
	u.pfs = []*proforma.Proforma{p2}
	frames(tt, 2)
	for _, want := range []string{"0 fatture mancanti", "In pari", "Fatturato totale in pari: in pari"} {
		if !tt.HasText(want) {
			t.Errorf("manca %q", want)
		}
	}
	u.pfs = nil
	frames(tt, 2)
	if tt.HasText("Ulteriore fatturabile") {
		t.Error("senza proforma la tile non va")
	}
}

// TestAspetto: schema e trasparenza sono quelli della sezione Aspetto di
// kiriGO, che li scrive in chiyukiappsrc per l'app; l'app segue il file.
func TestAspetto(t *testing.T) {
	u := testUI(t)
	if u.App.Settings == nil || u.App.Settings.NoAppearance {
		t.Fatal("niente Aspetto di kiriGO nelle impostazioni")
	}
	for _, s := range u.App.Settings.Sections {
		if s.Title == "Aspetto" || s.Title == "Schema colori" || s.Title == "Trasparenza" {
			t.Errorf("una sezione %q dell'app doppia quella di kiriGO", s.Title)
		}
	}
	prima := u.App.Palette().View
	if err := kde.WritePref("App][fatturas-actor", "ColorScheme", "nord"); err != nil {
		t.Fatal(err)
	}
	if s := kde.Current(); s.SchemeFrom != kde.FromPrefs || s.ColorScheme != "Nord" {
		t.Fatalf("schema %q da %q", s.ColorScheme, s.SchemeFrom)
	}
	nord, _ := kde.SchemeByID("nord")
	if v := u.App.Palette().View; v == prima || v != ui.RGB(nord.View.R, nord.View.G, nord.View.B) {
		t.Errorf("la palette non è quella di Nord: %v", v)
	}
	// tolta la scelta dell'app, vale quella comune di [General]
	if err := kde.WritePref("App][fatturas-actor", "ColorScheme", ""); err != nil {
		t.Fatal(err)
	}
	if err := kde.WritePref("General", "ColorScheme", "gruvbox-dark"); err != nil {
		t.Fatal(err)
	}
	if s := kde.Current(); s.SchemeFrom != kde.FromPrefs || !strings.HasPrefix(s.ColorScheme, "Gruvbox") {
		t.Errorf("la scelta comune non vale: %q da %q", s.ColorScheme, s.SchemeFrom)
	}
	// la trasparenza, allo stesso modo
	if err := kde.WritePref("App][fatturas-actor", "Transparency", "opaque"); err != nil {
		t.Fatal(err)
	}
	if s := kde.Current(); s.Transparency != kde.TransparencyOpaque || s.TransparencyFrom != kde.FromPrefs {
		t.Fatalf("trasparenza %v da %q", s.Transparency, s.TransparencyFrom)
	}
	if op := u.App.Opacity(); op != 1 {
		t.Errorf("opacità %v", op)
	}
	if st, _ := u.Real.LoadStato(); st.Schema != "" || st.Trasparenza != "" {
		t.Error("schema e trasparenza non devono stare nello stato")
	}
}

// La prima volta lo stato di una volta (o quello di partenza) va in
// chiyukiappsrc, senza coprire una scelta che c'è già, e lo stato si svuota.
func TestMigraPrefs(t *testing.T) {
	isolaPrefs(t)
	st := &settings.Store{Dir: t.TempDir()}
	if err := st.SaveStato(settings.Stato{Schema: "nord", Trasparenza: "opaque"}); err != nil {
		t.Fatal(err)
	}
	if err := kde.WritePref("App][fatturas-actor", "ColorScheme", "dracula"); err != nil {
		t.Fatal(err)
	}
	New(st)
	f := prefsFile()
	if !strings.Contains(f, "ColorScheme=dracula") || !strings.Contains(f, "Transparency=opaque") {
		t.Fatalf("chiyukiappsrc:\n%s", f)
	}
	if s, _ := st.LoadStato(); s.Schema != "" || s.Trasparenza != "" {
		t.Errorf("stato non svuotato: %+v", s)
	}
}

func TestRicevute(t *testing.T) {
	u := demoUI(t)
	u.demoOn = false
	a := u.Archivio()
	sc, _, _, _ := u.daPagare(a)
	if len(sc) == 0 || len(sc) > 6 {
		t.Fatalf("da pagare %d: le vecchie della demo dovrebbero essere pagate", len(sc))
	}
	u.open("ricevute")
	tt := ui.NewTester(u.View, 1300, 1400)
	frames(tt, 3)
	for _, want := range []string{"Spese " + itoa(u.Now().Year()), "Da pagare", "Fornitori", "Telefonia Finta S.p.A.", "Pagata"} {
		if !tt.HasText(want) {
			t.Errorf("manca %q: %v", want, tt.Texts())
		}
	}
	if !strings.Contains(u.ricevuteSub(a), "da pagare") && !strings.Contains(u.ricevuteSub(a), "scadut") {
		t.Errorf("sottotitolo %q", u.ricevuteSub(a))
	}
	// "Pagata" sulla prima: una in meno, e resta segnata
	if err := tt.Click("Pagata"); err != nil {
		t.Fatal(err)
	}
	frames(tt, 2)
	if left, _, _, _ := u.daPagare(a); len(left) != len(sc)-1 {
		t.Fatalf("dopo Pagata: %d, prima %d", len(left), len(sc))
	}
	if s, _ := u.Store.Load(); s.Pagate[sc[0].Doc.Chiave()] == "" {
		t.Error("non salvata")
	}
	// e dal dettaglio si toglie
	u.setPagata(sc[0].Doc, false)
	if left, _, _, _ := u.daPagare(a); len(left) != len(sc) {
		t.Error("non tolta")
	}
}

func TestSnapshots(t *testing.T) {
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		t.Skip("SNAP_OUT non c'è")
	}
	shots := []struct {
		name string
		w, h int
		set  func(u *UI)
	}{
		{"fatturato", 1300, 1000, func(u *UI) {}},
		{"fatture", 1300, 900, func(u *UI) { u.open("fatture") }},
		{"dettaglio", 1400, 900, func(u *UI) {
			u.open("fatture")
			u.App.Pages.Push(u.detailPage(u.Archivio().Docs[0]))
		}},
		{"proforma", 1400, 1100, func(u *UI) { u.newProforma(u.Archivio().Docs[0]) }},
		{"carte", 1300, 800, func(u *UI) { u.open("carte") }},
		{"impostazioni", 1000, 1000, nil},
		{"stretta", 520, 900, func(u *UI) {}},
		{"ridotta", 1300, 800, func(u *UI) { u.App.Sidebar.Collapsed = true }},
		{"demo-avviso", 1300, 800, nil},
		{"demo-impostazioni", 1300, 1100, nil},
		{"demo-fatturato", 1300, 800, nil},
		{"cartella", 1300, 800, nil},
		{"schema-nord", 1300, 900, func(u *UI) { _ = kde.WritePref("App][fatturas-actor", "ColorScheme", "nord") }},
		{"schema-rosepine-dawn", 1300, 800, func(u *UI) { _ = kde.WritePref("App][fatturas-actor", "ColorScheme", "rose-pine-dawn") }},
		{"opaca", 1300, 1100, func(u *UI) { _ = kde.WritePref("App][fatturas-actor", "Transparency", "opaque") }},
		{"demo-ricevute", 1300, 1300, nil},
	}
	for _, s := range shots {
		var u *UI
		var view func(*ui.Context) // la finestra, o una sezione delle impostazioni
		switch s.name {
		case "demo-avviso":
			u = demoUI(t)
		case "demo-impostazioni", "impostazioni":
			if s.name == "impostazioni" {
				u = testUI(t)
			} else {
				u = demoUI(t)
				u.demoOn = false
			}
			view = sezione(u, "generale")
		case "demo-ricevute":
			u = demoUI(t)
			u.demoOn = false
			u.open("ricevute")
		case "demo-fatturato":
			u = demoUI(t)
			u.demoOn = false
		case "cartella":
			u = demoUI(t)
			u.demoOn = false
			u.setDemo(false)
			u.askFolder()
		default:
			u = testUI(t)
		}
		u.App.Menu = u.menu() // come in NewWindow: il pulsante del menu in alto a sinistra
		u.App.MenuAtStart = true
		if s.set != nil {
			s.set(u)
		}
		if view == nil {
			view = u.View
		}
		tt := ui.NewTester(view, s.w, s.h)
		frames(tt, 3)
		f, err := os.Create(filepath.Join(out, s.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
	}
}
