// Package ui è la finestra di Fattura's Actor, in kiriGO (libchiyuki): la
// barra laterale con le sezioni (Fatturato, Fatture, Proforma, e in fondo
// Impostazioni & info; la carta intestata sta nel menu File) e la fila di pagine, dove i
// dettagli si aprono accanto all'elenco. In modalità di dimostrazione
// mostra i dati inventati del pacchetto demo, in una cartella loro.
package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/assets"
	"github.com/Kasull-454/fatturas-actor/internal/archivio"
	"github.com/Kasull-454/fatturas-actor/internal/demo"
	"github.com/Kasull-454/fatturas-actor/internal/fattura"
	"github.com/Kasull-454/fatturas-actor/internal/icone"
	"github.com/Kasull-454/fatturas-actor/internal/proforma"
	"github.com/Kasull-454/fatturas-actor/internal/settings"
)

// Nome e Versione dell'app.
const (
	Nome     = "Fattura's Actor"
	Versione = "0.1.0"
)

// UI è lo stato della finestra.
type UI struct {
	App kirigo.App
	// Real sono le impostazioni vere, con lo stato dell'app; Store quelle
	// in uso: Real, o quelle dei dati di dimostrazione.
	Real  *settings.Store
	Store *settings.Store
	Stato settings.Stato
	S     settings.Settings
	PF    proforma.Store
	// Now è l'ora (i test la fissano).
	Now func() time.Time
	// Sync fa leggere la cartella subito, non in background (per i test).
	Sync bool

	mu      sync.Mutex
	arch    *archivio.Archivio
	loading bool

	section string
	anno    int // l'anno del fatturato
	fatture fattureState
	pfs     []*proforma.Proforma
	edit    editState
	draft   settings.Settings // le impostazioni in modifica
	// draftOpen: draft è stato preso alla finestra delle impostazioni
	// aperta ora; draftSaved: «Salvate»
	draftOpen, draftSaved bool
	carte                 carteState
	ricev                 ricevuteState

	// il messaggio in fondo alla pagina
	status    string
	statusErr bool
	// la conferma (eliminare un proforma, una carta)
	confirmText string
	confirmDo   func()
	confirmOn   bool
	// il lavoro in corso (i PDF di tutte le fatture)
	busy string
	// l'avviso della modalità di dimostrazione, e la cartella dopo
	demoOn bool
	folder folderState
}

// New fa la finestra sulle impostazioni dello Store, e legge la cartella.
func New(st *settings.Store) *UI {
	u := &UI{Real: st, Store: st, Now: time.Now, section: "fatturato"}
	stato, err := st.LoadStato()
	if err != nil {
		u.setStatus("Stato non leggibile: "+err.Error(), true)
	}
	u.Stato = stato
	kde.SetAppID(settings.AppID) // la scelta per l'app in chiyukiappsrc, dal primo frame
	u.migraPrefs()               // prima della finestra: opaca, nasce opaca
	u.App.Title = Nome
	u.App.AppID = settings.AppID
	// la maschera in cima alla barra la riduce e la estende
	u.App.Sidebar = kirigo.Sidebar{Collapsible: true, Collapsed: stato.SidebarRidotta, Logo: icone.Maschera, LogoSize: 24,
		Title: Nome,
		// la barra ridotta la ricorda kiriGO, in chiyukiappsrc ([App][fatturas-
		// actor] SidebarCollapsed); SidebarRidotta dello stato è solo il punto
		// di partenza finché chiyukiappsrc non ce l'ha
	}
	u.App.Settings = u.settingsWindow() // «Impostazioni & info» in fondo alla barra
	u.anno = u.Now().Year()
	u.fatture.dir = 0
	u.fatture.limit = pageSize
	u.ricev.anno = u.anno
	u.activate()
	u.demoOn = u.Stato.Demo
	u.App.Pages.Push(u.fatturatoPage())
	u.drawer()
	return u
}

// activate legge le impostazioni in uso: le vere, o quelle dei dati di
// dimostrazione (rifatti con le date fino a oggi).
func (u *UI) activate() {
	u.Store = u.Real
	if u.Stato.Demo {
		st, err := demo.Prepara(u.Real.DemoDir(), u.Now())
		if err != nil {
			u.setStatus("Dati di dimostrazione non preparati: "+err.Error(), true)
		}
		u.Store = st
	}
	s, err := u.Store.Load()
	u.S = s
	if err != nil {
		u.setStatus("Impostazioni non leggibili: "+err.Error(), true)
	}
	u.PF = proforma.Store{Dir: u.Store.ProformaDir()}
	u.reloadProforma()
	u.App.Sidebar.Subtitle = "Fatture elettroniche"
	if u.Stato.Demo {
		u.App.Sidebar.Subtitle = "Modalità di dimostrazione"
	}
}

// setDemo attiva o disattiva la modalità di dimostrazione, e rilegge
// tutto; attivandola mostra l'avviso.
func (u *UI) setDemo(on bool) {
	if u.Stato.Demo == on {
		return
	}
	u.Stato.Demo = on
	u.saveStato()
	u.draftOpen = false // le impostazioni dell'altra modalità
	u.mu.Lock()
	u.arch = nil
	u.mu.Unlock()
	u.fatture = fattureState{limit: pageSize}
	u.ricev = ricevuteState{anno: u.Now().Year()}
	u.edit = editState{}
	u.anno = u.Now().Year()
	u.activate()
	if on {
		u.demoOn = true
	}
	u.Reload()
	u.open(u.section)
}

func (u *UI) saveStato() {
	if err := u.Real.SaveStato(u.Stato); err != nil {
		u.setStatus("Stato non salvato: "+err.Error(), true)
	}
}

// NewWindow apre la finestra, con il menu dell'app, e legge la cartella.
func (u *UI) NewWindow() *mygo.Window {
	u.App.Menu = u.menu()
	// il menu dell'app (l'hamburger) in alto a sinistra delle pagine, accanto
	// alla barra laterale, come nelle app libchiyuki: non fra i pulsanti della
	// finestra nella barra
	u.App.MenuAtStart = true
	w := u.App.NewWindow(mygo.WindowOptions{Width: 1240, Height: 800, Content: ui.View(u.View)})
	w.SetIcon(assets.Icon)
	u.Reload()
	return w
}

// View è la vista della finestra: quella di kiriGO e i dialoghi.
func (u *UI) View(c *ui.Context) {
	u.drawer()
	u.App.View(c)
	u.confirmDialog(c)
	u.demoDialog(c)
	u.folderDialog(c)
}

func (u *UI) invalidate() {
	if u.App.Window != nil {
		u.App.Window.Invalidate()
	}
}

// post esegue fn sul thread della finestra (subito, senza finestra).
func (u *UI) post(fn func()) {
	if u.App.Window != nil {
		u.App.Window.Update(fn)
		return
	}
	fn()
}

// Archivio è l'ultimo archivio letto (nil prima della prima lettura).
func (u *UI) Archivio() *archivio.Archivio {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.arch
}

// Reload legge di nuovo la cartella delle fatture, in background.
func (u *UI) Reload() {
	dir, sotto, piva := u.S.Cartella, u.S.Sottocartelle, u.S.PartitaIVA
	if dir == "" {
		u.mu.Lock()
		u.arch = nil
		u.mu.Unlock()
		return
	}
	u.mu.Lock()
	if u.loading {
		u.mu.Unlock()
		return
	}
	u.loading = true
	u.mu.Unlock()
	run := func() {
		a := archivio.Leggi(dir, sotto, piva)
		u.post(func() {
			u.mu.Lock()
			u.arch, u.loading = a, false
			u.mu.Unlock()
			if len(a.Docs) > 0 && !containsInt(a.Anni(), u.anno) {
				u.anno = a.Anni()[0]
			}
			u.invalidate()
		})
	}
	if u.Sync {
		run()
		return
	}
	go run()
}

func (u *UI) loadingNow() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.loading
}

func (u *UI) save() {
	if err := u.Store.Save(u.S); err != nil {
		u.setStatus("Impostazioni non salvate: "+err.Error(), true)
	}
}

func (u *UI) setStatus(s string, isErr bool) {
	u.status, u.statusErr = s, isErr
	u.invalidate()
}

func (u *UI) reloadProforma() {
	l, err := u.PF.List()
	if err != nil {
		u.setStatus("Proforma non leggibili: "+err.Error(), true)
	}
	u.pfs = l
}

type section struct {
	key, text, icon string
	svg             *ui.SVG
	page            func() *kirigo.Page
}

// sections sono le pagine. Nella barra laterale le prime; Carta intestata
// sta nel menu File. Impostazioni & info è la finestra di kiriGO
// (settingsWindow), con la sua voce in fondo alla barra.
func (u *UI) sections() []section {
	return []section{
		{"fatturato", "Fatturato", "", icone.Euro, u.fatturatoPage},
		{"fatture", "Fatture", icone.Fatture, nil, u.fatturePage},
		{"ricevute", "Ricevute", icone.Ricevute, nil, u.ricevutePage},
		{"proforma", "Proforma", icone.Proforma, nil, u.proformaPage},
		{"carte", "Carta intestata", icone.Carta, nil, u.cartePage},
	}
}

// drawer sono le voci della barra laterale, con i conteggi.
func (u *UI) drawer() {
	u.App.Drawer = u.App.Drawer[:0]
	a := u.Archivio()
	for _, s := range u.sections() {
		if s.key == "carte" {
			continue // nel menu File
		}
		sub := ""
		switch s.key {
		case "fatturato":
			if a != nil && len(a.Docs) > 0 {
				f := a.Fatturato(u.anno, u.fino())
				sub = fmt.Sprintf("%d: € %s", u.anno, fattura.Euro(f.Totali.Imponibile))
			}
		case "fatture":
			if a != nil {
				sub = fmt.Sprintf("%d documenti", len(a.Docs))
			}
		case "ricevute":
			if a != nil {
				sub = u.ricevuteSub(a)
			}
		case "proforma":
			if n := len(u.pfs); n > 0 {
				sub = fmt.Sprintf("%d salvati", n)
			}
		}
		u.App.Drawer = append(u.App.Drawer, kirigo.Action{Text: s.text, Icon: s.icon, SVG: s.svg, Subtitle: sub, Checked: u.section == s.key,
			Do: func() { u.open(s.key) }})
	}
}

// open mostra una sezione.
func (u *UI) open(key string) {
	for _, s := range u.sections() {
		if s.key == key {
			u.section = key
			u.status = ""
			u.App.Pages.ReplaceAll(s.page())
			u.invalidate()
			return
		}
	}
}

// fino è il giorno fino a cui contare il fatturato dell'anno scelto: oggi,
// o il 31 dicembre di un anno passato.
func (u *UI) fino() time.Time {
	now := u.Now()
	if u.anno < now.Year() {
		return time.Date(u.anno, 12, 31, 0, 0, 0, 0, time.Local)
	}
	return now
}

// chooseFolder apre il dialogo per scegliere una cartella, fuori dal thread
// della finestra, e passa la scelta a done sul thread della finestra.
func (u *UI) chooseFolder(title, start string, done func(string)) {
	w := u.App.Window
	if w == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: w, Title: title, DefaultPath: start, Directory: true, CreateDirectories: true})
		if err != nil || len(paths) == 0 {
			return
		}
		w.Update(func() { done(paths[0]) })
	}()
}

// chooseArchive sceglie la cartella delle fatture e la legge.
func (u *UI) chooseArchive() {
	u.chooseFolder("Cartella delle fatture XML", u.S.Cartella, func(p string) {
		u.S.Cartella = p
		u.draft.Cartella = p
		u.save()
		u.Reload()
		u.invalidate()
	})
}

func (u *UI) openPath(p string) {
	if u.App.Window == nil {
		return
	}
	go func() {
		if err := mygo.Shell.OpenPath(p); err != nil {
			u.post(func() { u.setStatus("Non si apre "+filepath.Base(p)+": "+err.Error(), true) })
		}
	}()
}

func (u *UI) showInFolder(p string) {
	if u.App.Window == nil {
		return
	}
	go mygo.Shell.ShowItemInFolder(p)
}

func (u *UI) menu() *mygo.Menu {
	open := func(key string) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { u.open(key) }
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "File", Submenu: []*mygo.MenuItem{
			{Label: "Scegli la cartella delle fatture…", Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) { u.chooseArchive() }},
			{Label: "Rileggi la cartella", Accelerator: "F5", Click: func(*mygo.MenuItem, *mygo.Window) { u.Reload() }},
			mygo.Separator(),
			{Label: "Nuovo proforma", Accelerator: "CmdOrCtrl+N", Click: func(*mygo.MenuItem, *mygo.Window) { u.newProforma(nil) }},
			{Label: "Crea i PDF delle fatture", Accelerator: "CmdOrCtrl+Shift+P", Click: func(*mygo.MenuItem, *mygo.Window) {
				u.open("fatture")
				u.allPDF()
			}},
			mygo.Separator(),
			{Label: "Carta intestata…", Accelerator: "CmdOrCtrl+5", Click: open("carte")},
			mygo.Separator(),
			{Label: "Impostazioni & info…", Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) { u.App.OpenSettings("") }},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Label: "Visualizza", Submenu: []*mygo.MenuItem{
			{Label: "Fatturato", Accelerator: "CmdOrCtrl+1", Click: open("fatturato")},
			{Label: "Fatture", Accelerator: "CmdOrCtrl+2", Click: open("fatture")},
			{Label: "Ricevute", Accelerator: "CmdOrCtrl+3", Click: open("ricevute")},
			{Label: "Proforma", Accelerator: "CmdOrCtrl+4", Click: open("proforma")},
			mygo.Separator(),
			{Label: "Riduci o estendi la barra laterale", Accelerator: "CmdOrCtrl+B",
				Click: func(*mygo.MenuItem, *mygo.Window) { u.App.Sidebar.Toggle(); u.invalidate() }},
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Label: "Aiuto", Submenu: []*mygo.MenuItem{{Label: "Informazioni su " + Nome, Click: func(*mygo.MenuItem, *mygo.Window) { u.App.OpenSettings(kirigo.AboutKey) }}}},
	})
}

// confirmDialog chiede un sì prima di eliminare.
func (u *UI) confirmDialog(c *ui.Context) {
	if u.confirmDo == nil {
		return
	}
	ui.Modal(c, &u.confirmOn, func() {
		ui.Column(c).Gap(12).MaxWidth(480).Children(func() {
			ui.Text(c, u.confirmText).FontSize(15).Bold()
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "Annulla").Clicked() {
					u.confirmOn = false
				}
				if ui.PrimaryButton(c, "Elimina").AutoFocus().Clicked() {
					u.confirmOn = false
					u.confirmDo()
				}
			})
		})
	})
	if !u.confirmOn {
		u.confirmDo = nil
	}
}

func (u *UI) ask(text string, do func()) {
	u.confirmText, u.confirmDo, u.confirmOn = text, do, true
	u.invalidate()
}

// statusLine è il messaggio dell'ultima azione, in fondo alla pagina.
func (u *UI) statusLine(c *ui.Context, pc *kirigo.PageContext) {
	if u.busy != "" {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Spinner(c).Size(14, 14)
			ui.Text(c, u.busy).TextColor(pc.Palette.MutedText)
		})
	}
	if u.status == "" {
		return
	}
	kind := kirigo.Positive
	if u.statusErr {
		kind = kirigo.Error
	}
	kirigo.InlineMessage(c, pc, kind, u.status)
}

// euro è "€ 1.234,56".
func euro(cents int64) string { return "€ " + fattura.Euro(cents) }

func containsInt(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func itoa(i int) string { return strconv.Itoa(i) }

// exists dice se un file c'è.
func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// iconText è un'icona del tema accanto a un testo.
func iconText(c *ui.Context, p kirigo.Palette, icon, text string, color ui.Color) {
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		if svg := kirigo.Icon(icon, 16); svg != nil {
			ui.Icon(c, svg).Size(16, 16).TextColor(color)
		}
		ui.Text(c, text).TextColor(color)
	})
}
