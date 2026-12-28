package ui

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/icone"
)

// sidebarFooter è la voce Impostazioni & info in fondo alla barra laterale,
// disegnata come le voci di kiriGO (stile e colori del tema).
func (u *UI) sidebarFooter(c *ui.Context, collapsed bool) {
	const text = "Impostazioni & info"
	p, st := u.App.Palette(), u.App.CurrentStyle()
	un := u.App.Units
	if un.GridUnit == 0 {
		un = kirigo.DefaultUnits
	}
	accent := p.Accent
	if st.HasAccent {
		accent = st.Accent
	}
	hover := p.Hover
	if st.HoverTone {
		hover = p.Text
	}
	tint := func(e ui.Element, t kirigo.Tint, col ui.Color) {
		e.Background(col.Alpha(t.Fill))
		if t.Outline > 0 {
			e.Border(1, col.Alpha(t.Outline))
		}
	}
	checked := u.section == "impostazioni"
	fg := p.Text
	if checked {
		switch {
		case st.SelectedWhite:
			fg = ui.Hex("#ffffff")
		case st.SelectedText:
			fg = p.AccentText
		}
	}
	row := ui.ButtonBase(c.Key("fatturas-impostazioni")).Height(34).Radius(st.FrameRadius).Padding(0, un.LargeSpacing).
		AlignSelf(ui.Stretch).Label(text).Cursor(ui.CursorPointer)
	if collapsed {
		row.Padding(0).Center().Tooltip(text)
	}
	switch {
	case checked:
		tint(row, st.Selected, accent)
	case row.Pressed():
		tint(row, st.Pressed, hover)
	case row.Hovered():
		tint(row, st.Hovered, hover)
	}
	row.Transition(ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond})
	row.Children(func() {
		inner := ui.Row(c).Gap(un.LargeSpacing).AlignItems(ui.Center).Grow(1).MinWidth(0)
		if collapsed {
			inner.Justify(ui.Center)
		}
		inner.Children(func() {
			if svg := kirigo.Icon(icone.Impostazioni, un.IconSmall); svg != nil {
				ui.Icon(c, svg).Size(un.IconSmall, un.IconSmall).TextColor(fg).Shrink(0)
			}
			if !collapsed {
				ui.Text(c, text).TextColor(fg).SingleLine().Ellipsis("…").Grow(1).Shrink(1).MinWidth(0)
			}
		})
	})
	if row.Clicked() {
		u.open("impostazioni")
	}
}

// askFolder apre il pop-up che chiede quale cartella di fatture gestire.
func (u *UI) askFolder() {
	u.folder = folderState{on: true, path: u.S.Cartella, sotto: u.S.Sottocartelle}
	u.invalidate()
}

// folderState è il pop-up della cartella.
type folderState struct {
	on    bool
	path  string
	sotto bool
}

// folderDialog chiede la cartella delle fatture XML, dopo la dimostrazione.
func (u *UI) folderDialog(c *ui.Context) {
	if !u.folder.on {
		return
	}
	p := u.App.Palette()
	fs := &u.folder
	ui.Modal(c, &fs.on, func() {
		ui.Column(c).Gap(12).MaxWidth(560).MinWidth(460).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				if svg := kirigo.Icon(icone.Cartella, 24); svg != nil {
					ui.Icon(c, svg).Size(24, 24).TextColor(p.Accent)
				}
				ui.Text(c, "Quale cartella vuoi gestire?").FontSize(17).Bold()
			})
			ui.Text(c, "La modalità di dimostrazione è spenta. Scegli la cartella con le tue fatture elettroniche XML "+
				"(anche firmate .p7m): "+Nome+" le legge tutte e ne fa i conti. La puoi cambiare quando vuoi in Impostazioni & info.")
			ui.Row(c).Gap(6).Children(func() {
				ui.TextInput(c, &fs.path).Placeholder("Nessuna cartella").Label("Cartella delle fatture XML").Grow(1)
				if ui.Button(c, "Scegli…").Label("Scegli la cartella delle fatture XML").Clicked() {
					u.chooseFolder("Cartella delle fatture XML", fs.path, func(s string) { fs.path = s; u.invalidate() })
				}
			})
			ui.Checkbox(c, &fs.sotto, "Leggi anche le sottocartelle")
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "Più tardi").Clicked() {
					fs.on = false
				}
				ok := ui.PrimaryButton(c, "Usa questa cartella")
				if strings.TrimSpace(fs.path) == "" {
					ok.Disabled(true)
				}
				if ok.Clicked() && strings.TrimSpace(fs.path) != "" {
					fs.on = false
					u.useFolder(strings.TrimSpace(fs.path), fs.sotto)
				}
			})
		})
	})
}

// useFolder fa gestire la cartella dir, e mostra il fatturato.
func (u *UI) useFolder(dir string, sotto bool) {
	u.S.Cartella, u.S.Sottocartelle = dir, sotto
	u.draft.Cartella, u.draft.Sottocartelle = dir, sotto
	u.save()
	u.mu.Lock()
	u.arch = nil
	u.mu.Unlock()
	u.Reload()
	u.open("fatturato")
}

// demoText è l'avviso della modalità di dimostrazione.
const demoText = "Stai provando " + Nome + " con dati inventati: un'illustratrice nel forfettario, i suoi clienti, " +
	"le fatture dall'inizio dell'anno scorso a oggi, tre proforma e una carta intestata. Quello che cambi resta nei " +
	"dati di prova, lontano dai tuoi."

const demoHow = "Per usare le tue fatture disattivala: qui sotto, o in Impostazioni & info → Modalità di dimostrazione. " +
	"Per riattivarla riaccendi lo stesso interruttore."

// demoDialog è l'avviso della modalità di dimostrazione, all'avvio e
// quando la si riattiva.
func (u *UI) demoDialog(c *ui.Context) {
	if !u.demoOn || !u.Stato.Demo {
		u.demoOn = false
		return
	}
	p := u.App.Palette()
	ui.Modal(c, &u.demoOn, func() {
		ui.Column(c).Gap(12).MaxWidth(540).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icone.Maschera).Size(28, 28).TextColor(p.Accent)
				ui.Text(c, "Modalità di dimostrazione").FontSize(17).Bold()
			})
			ui.Text(c, demoText)
			ui.Text(c, demoHow).TextColor(p.MutedText)
			ui.Row(c).Gap(8).Wrap().Justify(ui.End).Children(func() {
				if ui.Button(c, "Chiudi e disattiva la modalità dimostrazione").Clicked() {
					u.demoOn = false
					u.setDemo(false)
					u.askFolder()
				}
				if ui.PrimaryButton(c, "Chiudi").AutoFocus().Clicked() {
					u.demoOn = false
				}
			})
		})
	})
}
