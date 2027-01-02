package ui

import (
	"runtime"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/assets"
	"github.com/Kasull-454/fatturas-actor/internal/archivio"
	"github.com/Kasull-454/fatturas-actor/internal/fattura"
	"github.com/Kasull-454/fatturas-actor/internal/icone"
	"github.com/Kasull-454/fatturas-actor/internal/settings"
)

// settingsWindow sono le impostazioni nella finestra standard di kiriGO:
// «Impostazioni & info» in fondo alla barra laterale la apre. Generale è
// di Fattura's Actor; dopo viene l'Aspetto di kiriGO (stile, schema
// colori, trasparenza, pulsanti della finestra, lingua), che scrive la
// scelta per quest'app in chiyukiappsrc ([App][fatturas-actor]); in fondo
// Informazioni.
func (u *UI) settingsWindow() *kirigo.Settings {
	return &kirigo.Settings{
		Sections: []kirigo.SettingsSection{
			{Key: "generale", Title: "Generale", Icon: icone.Impostazioni, Content: u.generaleSection},
		},
		About: kirigo.About{
			Image:   appIcon,
			Name:    Nome,
			Tagline: "Le fatture elettroniche già in XML: il fatturato fino a oggi, i PDF in stile AssoSoftware e i proforma sulla carta intestata.",
			Version: Versione + " · " + runtime.GOOS + "/" + runtime.GOARCH,
			License: "MIT",
			Website: "https://github.com/Kasull-454/fatturas-actor",
			Credits: []kirigo.Credit{
				{Name: "go-pdf/fpdf", What: "i PDF", URL: "https://github.com/go-pdf/fpdf"},
				{Name: "gofpdi", What: "la carta intestata nei PDF", URL: "https://github.com/phpdave11/gofpdi"},
				{Name: "Liberation Sans", What: "il carattere dei PDF, OFL"},
			},
			Content: u.infoNote,
		},
		// le modifiche non salvate si perdono chiudendo la finestra
		OnClose: func() { u.draftOpen = false },
	}
}

// generaleSection è la sezione Generale: la modalità di dimostrazione, le
// cartelle, i PDF e i dati dell'azienda, che si salvano con «Salva».
func (u *UI) generaleSection(c *ui.Context, pc *kirigo.PageContext) {
	if !u.draftOpen { // la finestra aperta ora: le impostazioni come sono
		u.draft, u.draftSaved, u.draftOpen = u.S, false, true
	}
	p := pc.Palette
	u.demoCard(c, pc)
	d := &u.draft
	a := u.Archivio()
	folder := func(label string, v *string, placeholder, title string) {
		ui.Row(c).Gap(6).Grow(1).Children(func() {
			ui.TextInput(c, v).Placeholder(placeholder).Label(label).Grow(1)
			if ui.Button(c, "Scegli…").Label("Scegli: " + label).Clicked() {
				u.chooseFolder(title, *v, func(s string) { *v = s; u.invalidate() })
			}
		})
	}
	kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
		f.Section("Fatture")
		f.Row("Cartella degli XML", func() { folder("Cartella degli XML", &d.Cartella, "Nessuna cartella", "Cartella delle fatture XML") })
		f.Row("Sottocartelle", func() { ui.Checkbox(c, &d.Sottocartelle, "Leggi anche le sottocartelle") })
		f.Row("La tua partita IVA", func() {
			ph := "Trovata da sola: il cedente più frequente"
			if a != nil && a.PIVA != "" && d.PartitaIVA == "" {
				ph = "Trovata: " + a.PIVA
			}
			ui.TextInput(c, &d.PartitaIVA).Placeholder(ph).Label("La tua partita IVA").Width(300)
		})
		f.Section("PDF")
		f.Row("Cartella dei PDF", func() {
			folder("Cartella dei PDF delle fatture", &d.CartellaPDF, "Accanto agli XML", "Cartella dei PDF")
		})
		f.Row("PDF già fatti", func() { ui.Checkbox(c, &d.SovrascriviPDF, "Rifalli quando si creano tutti i PDF") })
		f.Row("PDF dei proforma", func() {
			folder("Cartella dei PDF dei proforma", &d.CartellaProformaPDF, "Documenti/Proforma", "Cartella dei PDF dei proforma")
		})

		f.Section("Azienda, per i proforma")
		az := &d.Azienda
		f.Row("Denominazione", func() { ui.TextInput(c, &az.Denominazione).Label("Denominazione").Grow(1) })
		f.Row("P.IVA e C.F.", func() {
			ui.Row(c).Gap(6).Grow(1).Children(func() {
				ui.TextInput(c, &az.PIVA).Placeholder("Partita IVA").Label("Partita IVA dell'azienda").Grow(1)
				ui.TextInput(c, &az.CF).Placeholder("Codice fiscale").Label("Codice fiscale dell'azienda").Grow(1)
			})
		})
		f.Row("Indirizzo", func() { ui.TextInput(c, &az.Indirizzo).Label("Indirizzo dell'azienda").Grow(1) })
		f.Row("CAP, comune, prov.", func() {
			ui.Row(c).Gap(6).Grow(1).Children(func() {
				ui.TextInput(c, &az.CAP).Placeholder("CAP").Label("CAP dell'azienda").Width(80)
				ui.TextInput(c, &az.Comune).Placeholder("Comune").Label("Comune dell'azienda").Grow(1)
				ui.TextInput(c, &az.Provincia).Placeholder("Prov.").Label("Provincia dell'azienda").Width(60)
			})
		})
		f.Row("Contatti", func() {
			ui.Row(c).Gap(6).Grow(1).Children(func() {
				ui.TextInput(c, &az.Email).Placeholder("Email").Label("Email").Grow(1)
				ui.TextInput(c, &az.PEC).Placeholder("PEC").Label("PEC").Grow(1)
				ui.TextInput(c, &az.Telefono).Placeholder("Telefono").Label("Telefono").Width(140)
			})
		})
		f.Row("Regime fiscale", func() {
			codes := make([]string, 0, len(fattura.RegimiFiscali))
			for k := range fattura.RegimiFiscali {
				codes = append(codes, k)
			}
			sort.Strings(codes)
			labels := make([]string, len(codes))
			sel := ""
			for i, k := range codes {
				labels[i] = fattura.Desc(fattura.RegimiFiscali, k)
				if k == az.RegimeFiscale {
					sel = labels[i]
				}
			}
			if ui.Select(c, &sel, labels).Label("Regime fiscale").MinWidth(320).Changed() {
				az.RegimeFiscale, _, _ = strings.Cut(sel, " ")
			}
		})
		f.Row("IBAN e banca", func() {
			ui.Row(c).Gap(6).Grow(1).Children(func() {
				ui.TextInput(c, &az.IBAN).Placeholder("IBAN").Label("IBAN").Grow(2)
				ui.TextInput(c, &az.Banca).Placeholder("Banca").Label("Banca").Grow(1)
			})
		})
		if a != nil && len(a.Docs) > 0 {
			f.Row("", func() {
				if ui.Button(c, "Prendi i dati dall'ultima fattura emessa").Clicked() {
					fillAzienda(a, az)
				}
			})
		}
	})
	ui.Row(c).Gap(8).Padding(12, 0, 0, 0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
		if u.draftSaved {
			ui.Text(c, "Salvate").TextColor(p.Positive).Grow(1)
		}
		if ui.Button(c, "Annulla le modifiche").Clicked() {
			u.draft, u.draftSaved = u.S, false
		}
		if ui.PrimaryButton(c, "Salva").Clicked() {
			reread := d.Cartella != u.S.Cartella || d.Sottocartelle != u.S.Sottocartelle
			piva := d.PartitaIVA != u.S.PartitaIVA
			// le carte e i numeri si cambiano altrove: non tornano indietro
			d.CarteIntestate, d.CartaPredefinita, d.ProssimoProforma = u.S.CarteIntestate, u.S.CartaPredefinita, u.S.ProssimoProforma
			u.S = *d
			u.save()
			u.draftSaved = true
			switch {
			case reread:
				u.Reload()
			case piva && a != nil:
				a.SetPIVA(d.PartitaIVA)
			}
		}
	})
	ui.Text(c, "Impostazioni in "+u.Store.File()).FontSize(11).TextColor(p.MutedText).Selectable()
	u.statusLine(c, pc)
}

// fillAzienda mette nei dati dell'azienda quelli del cedente dell'ultima
// fattura emessa, dove mancano.
func fillAzienda(a *archivio.Archivio, az *settings.Azienda) {
	for _, d := range a.Docs {
		if d.Dir != archivio.Emessa {
			continue
		}
		s := &d.F.Header.CedentePrestatore
		set := func(dst *string, v string) {
			if *dst == "" {
				*dst = v
			}
		}
		set(&az.Denominazione, s.Nome())
		set(&az.PIVA, s.PIVA())
		set(&az.CF, s.DatiAnagrafici.CodiceFiscale)
		set(&az.Indirizzo, strings.TrimSpace(s.Sede.Indirizzo+" "+s.Sede.NumeroCivico))
		set(&az.CAP, s.Sede.CAP)
		set(&az.Comune, s.Sede.Comune)
		set(&az.Provincia, s.Sede.Provincia)
		set(&az.Nazione, s.Sede.Nazione)
		set(&az.RegimeFiscale, s.DatiAnagrafici.RegimeFiscale)
		if ct := s.Contatti; ct != nil {
			set(&az.Email, ct.Email)
			set(&az.Telefono, ct.Telefono)
		}
		for _, p := range d.B().DatiPagamento {
			for _, x := range p.DettaglioPagamento {
				set(&az.IBAN, x.IBAN)
				set(&az.Banca, x.IstitutoFinanziario)
			}
		}
		return
	}
}

var appIcon = ui.MustParseSVG(assets.SVG)

// infoNote sono le note sul programma, in Informazioni sotto i
// riconoscimenti.
func (u *UI) infoNote(c *ui.Context, pc *kirigo.PageContext) {
	ui.Column(c).Gap(3).Children(func() {
		for _, l := range []string{
			"Legge FatturaPA 1.2 (FPR12 e FPA12), anche firmata (.p7m) e in base64; salta ricevute e metadati dello SdI.",
			"Il fatturato conta fatture, parcelle, acconti, note di debito e (in meno) le note di credito; non le autofatture.",
			"Il PDF è un documento di cortesia impaginato come il foglio di stile AssoSoftware: l'originale resta l'XML.",
		} {
			ui.Text(c.Key(l), "· "+l).FontSize(12.5).TextColor(pc.Palette.MutedText)
		}
	})
}

// demoCard è l'interruttore della modalità di dimostrazione.
func (u *UI) demoCard(c *ui.Context, pc *kirigo.PageContext) {
	p := pc.Palette
	kirigo.Card(c, pc, func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icone.Maschera).Size(22, 22).TextColor(p.Accent).Shrink(0)
			ui.Column(c).Gap(2).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, "Modalità di dimostrazione").Bold()
				if u.Stato.Demo {
					ui.Text(c, "Attiva: fatture, clienti, proforma e carta intestata sono inventati, e le impostazioni qui sotto "+
						"sono le loro. Spegnila per usare le tue fatture.").FontSize(12.5).TextColor(p.MutedText)
				} else {
					ui.Text(c, "Spenta: vedi le tue fatture. Accendila per provare l'app con dati inventati, senza toccare i tuoi.").
						FontSize(12.5).TextColor(p.MutedText)
				}
			})
			on := u.Stato.Demo
			if ui.Switch(c, &on).Label("Modalità di dimostrazione").Shrink(0).Changed() {
				u.setDemo(on)
			}
		})
	})
}
