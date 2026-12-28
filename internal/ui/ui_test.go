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

// demoUI è la finestra al primo avvio: la modalità di dimostrazione.
func demoUI(t *testing.T) *UI {
	t.Helper()
	if os.Getenv("SNAP_KDE") == "" {
		t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	}
	u := New(&settings.Store{Dir: t.TempDir()})
	u.Sync = true
	u.Reload()
	return u
}

func TestDemo(t *testing.T) {
	u := demoUI(t)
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
	// le impostazioni in fondo alla barra
	if err := tt.Click("Impostazioni & info"); err != nil {
		t.Fatal(err)
	}
	frames(tt, 2)
	if u.section != "impostazioni" || !tt.HasText(Nome) || u.draft.Azienda.Denominazione != "Laura Bianchi" {
		t.Fatalf("impostazioni: %v", tt.Texts())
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

func TestSchema(t *testing.T) {
	u := testUI(t)
	defer kde.SetScheme(nil)
	prima := u.App.Palette().View
	u.open("impostazioni")
	tt := ui.NewTester(u.View, 1300, 1000)
	frames(tt, 2)
	if !tt.HasText("Schema colori") || !tt.HasText(schemaSistema) {
		t.Fatalf("niente selettore: %v", tt.Texts())
	}
	u.setSchema("nord")
	if s := kde.Current(); s.SchemeFrom != kde.FromApp || s.ColorScheme != "Nord" {
		t.Fatalf("schema %q da %q", s.ColorScheme, s.SchemeFrom)
	}
	nord, _ := kde.SchemeByID("nord")
	if v := u.App.Palette().View; v == prima || v != ui.RGB(nord.View.R, nord.View.G, nord.View.B) {
		t.Errorf("la palette non è quella di Nord: %v", v)
	}
	if st, _ := u.Real.LoadStato(); st.Schema != "nord" {
		t.Error("schema non salvato")
	}
	// al prossimo avvio lo rimette
	kde.SetScheme(nil)
	u2 := New(u.Real)
	_ = u2
	if kde.Current().SchemeFrom != kde.FromApp {
		t.Error("non rimesso all'avvio")
	}
	u.setSchema("")
	if kde.Current().SchemeFrom == kde.FromApp {
		t.Error("ancora quello dell'app")
	}
	// tutti i nomi in italiano dove servono, e niente doppioni
	seen := map[string]bool{}
	for _, s := range schemi() {
		if seen[s.nome] {
			t.Errorf("due schemi %q", s.nome)
		}
		seen[s.nome] = true
	}
	if !seen["Brezza"] || !seen["Brezza scuro"] || !seen["Nord"] {
		t.Errorf("schemi: %v", seen)
	}
}

func TestTrasparenza(t *testing.T) {
	u := testUI(t)
	defer kde.SetTransparency(kde.TransparencyUnset)
	u.open("impostazioni")
	tt := ui.NewTester(u.View, 1300, 1100)
	frames(tt, 2)
	if !tt.HasText("Trasparenza") || !tt.HasText(trasparenzaSistema) {
		t.Fatalf("niente scelta: %v", tt.Texts())
	}
	u.setTrasparenza(true)
	if s := kde.Current(); s.Transparency != kde.TransparencyOpaque || s.TransparencyFrom != kde.FromApp {
		t.Fatalf("trasparenza %v da %q", s.Transparency, s.TransparencyFrom)
	}
	if op := u.App.Opacity(); op != 1 {
		t.Errorf("opacità %v", op)
	}
	if st, _ := u.Real.LoadStato(); st.Trasparenza != "opaque" {
		t.Errorf("non salvata: %q", st.Trasparenza)
	}
	// al prossimo avvio la rimette, prima della finestra
	kde.SetTransparency(kde.TransparencyUnset)
	New(u.Real)
	if kde.Current().Transparency != kde.TransparencyOpaque {
		t.Error("non rimessa all'avvio")
	}
	u.setTrasparenza(false)
	if s := kde.Current(); s.TransparencyFrom == kde.FromApp {
		t.Errorf("ancora quella dell'app: %+v", s.TransparencyFrom)
	}
	if st, _ := u.Real.LoadStato(); st.Trasparenza != "" {
		t.Errorf("salvata %q", st.Trasparenza)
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
		{"impostazioni", 1300, 1000, func(u *UI) { u.open("impostazioni") }},
		{"stretta", 520, 900, func(u *UI) {}},
		{"ridotta", 1300, 800, func(u *UI) { u.App.Sidebar.Collapsed = true }},
		{"demo-avviso", 1300, 800, nil},
		{"demo-impostazioni", 1300, 1100, nil},
		{"demo-fatturato", 1300, 800, nil},
		{"cartella", 1300, 800, nil},
		{"schema-nord", 1300, 900, func(u *UI) { u.setSchema("nord"); u.open("impostazioni") }},
		{"schema-rosepine-dawn", 1300, 800, func(u *UI) { u.setSchema("rose-pine-dawn") }},
		{"opaca", 1300, 1100, func(u *UI) { u.setTrasparenza(true); u.open("impostazioni") }},
		{"demo-ricevute", 1300, 1300, nil},
	}
	for _, s := range shots {
		var u *UI
		switch s.name {
		case "demo-avviso":
			u = demoUI(t)
		case "demo-impostazioni":
			u = demoUI(t)
			u.demoOn = false
			u.open("impostazioni")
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
		if s.set != nil {
			s.set(u)
		}
		tt := ui.NewTester(u.View, s.w, s.h)
		frames(tt, 3)
		f, err := os.Create(filepath.Join(out, s.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
		kde.SetScheme(nil)
		kde.SetTransparency(kde.TransparencyUnset)
	}
}
