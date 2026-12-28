package ui

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/archivio"
	"github.com/Kasull-454/fatturas-actor/internal/fattura"
	"github.com/Kasull-454/fatturas-actor/internal/icone"
)

var mesi = []string{"Gen", "Feb", "Mar", "Apr", "Mag", "Giu", "Lug", "Ago", "Set", "Ott", "Nov", "Dic"}

func (u *UI) fatturatoPage() *kirigo.Page {
	return &kirigo.Page{Title: "Fatturato", Key: "fatturato",
		Actions: []kirigo.Action{
			{Text: "Rileggi", Icon: icone.Aggiorna, Do: u.Reload},
			{Text: "Scegli la cartella", Icon: icone.Cartella, Do: u.chooseArchive},
		},
		Content: u.fatturatoContent}
}

// noArchive è quello che si vede senza una cartella, o mentre si legge.
func (u *UI) noArchive(c *ui.Context, pc *kirigo.PageContext) bool {
	a := u.Archivio()
	switch {
	case u.S.Cartella == "":
		kirigo.PlaceholderMessage(c, pc, icone.Cartella, "Scegli la cartella delle fatture",
			"Fattura's Actor legge tutti gli XML (anche firmati .p7m) della cartella e delle sottocartelle, e ne fa i conti.")
		ui.Row(c).Justify(ui.Center).Children(func() {
			if ui.PrimaryButton(c, "Scegli la cartella…").Clicked() {
				u.chooseArchive()
			}
		})
		return true
	case a == nil:
		ui.Row(c).Gap(8).Padding(40, 0).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ui.Spinner(c).Size(18, 18)
			ui.Text(c, "Lettura di "+u.S.Cartella+"…").TextColor(pc.Palette.MutedText)
		})
		return true
	case len(a.Docs) == 0:
		kirigo.PlaceholderMessage(c, pc, icone.Avviso, "Nessuna fattura in questa cartella",
			"In "+a.Dir+" non c'è nessun file .xml o .xml.p7m che sia una fattura elettronica.")
		u.archiveNotes(c, pc, a)
		return true
	}
	return false
}

func (u *UI) fatturatoContent(c *ui.Context, pc *kirigo.PageContext) {
	if u.noArchive(c, pc) {
		return
	}
	a := u.Archivio()
	p := pc.Palette
	f := a.Fatturato(u.anno, u.fino())

	// L'anno e fino a quando
	ui.Row(c).Gap(10).AlignItems(ui.Center).Wrap().Children(func() {
		kirigo.Heading(c, pc, "Fatturato "+itoa(u.anno), 1)
		anni := a.Anni()
		if !containsInt(anni, u.anno) {
			anni = append([]int{u.anno}, anni...)
		}
		opts := make([]string, len(anni))
		for i, y := range anni {
			opts[i] = itoa(y)
		}
		sel := itoa(u.anno)
		if ui.Select(c, &sel, opts).Label("Anno").Width(100).Changed() {
			if y, err := strconv.Atoi(sel); err == nil {
				u.anno = y
			}
		}
		ui.Spacer(c)
		if u.loadingNow() {
			ui.Spinner(c).Size(14, 14)
		}
		fino := "al " + f.Fino.Format("02-01-2006")
		if f.Fino.Year() == u.Now().Year() {
			fino = "fino a oggi, " + f.Fino.Format("02-01-2006")
		}
		ui.Text(c, fino).TextColor(p.MutedText)
	})
	if a.Azienda.Nome != "" {
		ui.Text(c, a.Azienda.Nome+" · P.IVA "+a.PIVA).TextColor(p.MutedText)
	}

	// I numeri
	ui.Row(c).Gap(12).Wrap().AlignItems(ui.Stretch).Children(func() {
		delta := ""
		if f.Precedente.Imponibile != 0 {
			d := float64(f.Totali.Imponibile-f.Precedente.Imponibile) / float64(abs(f.Precedente.Imponibile)) * 100
			delta = fmt.Sprintf("%+.1f%% sull'anno prima (%s)", d, euro(f.Precedente.Imponibile))
		} else {
			delta = "nessuna fattura l'anno prima nello stesso periodo"
		}
		u.stat(c, pc, "Fatturato (imponibile)", euro(f.Totali.Imponibile), delta, true)
		u.fatturabileStat(c, pc, f.Totali.Imponibile)
	})
	u.documentiStat(c, pc, f.Totali)

	if f.Forfettario {
		frac := float64(f.Totali.Imponibile) / float64(archivio.SogliaForfettario)
		kirigo.Card(c, pc, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				kirigo.Heading(c, pc, "Soglia del regime forfettario", 3).Grow(1)
				ui.Text(c, fmt.Sprintf("%s di € 85.000,00 · %.1f%%", euro(f.Totali.Imponibile), frac*100)).TextColor(p.ViewText)
			})
			bar := ui.Progress(c, min(frac, 1)).Label("Soglia del regime forfettario").FillWidth()
			if frac > 0.9 {
				bar.TextColor(p.Negative)
			}
			left := archivio.SogliaForfettario - f.Totali.Imponibile
			msg := "Restano " + euro(left) + " prima della soglia."
			if left < 0 {
				msg = "Soglia superata di " + euro(-left) + ": oltre € 100.000 si esce dal regime nell'anno stesso."
			}
			ui.Text(c, msg+" Conta la data della fattura: per il forfettario vale l'incassato.").FontSize(12).TextColor(p.MutedText)
		})
	}

	// I mesi
	kirigo.Card(c, pc, func() {
		kirigo.Heading(c, pc, "Per mese", 3)
		u.bars(c, pc, f)
	})

	// I clienti
	if len(f.Clienti) > 0 {
		kirigo.Card(c, pc, func() {
			kirigo.Heading(c, pc, "Clienti", 3)
			n := min(len(f.Clienti), 12)
			for i, cl := range f.Clienti[:n] {
				share := 0.0
				if f.Totali.Imponibile != 0 {
					share = float64(cl.Imponibile) / float64(f.Totali.Imponibile)
				}
				ui.Row(c.Key(i)).Gap(10).AlignItems(ui.Center).Padding(3, 0).Children(func() {
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						ui.Text(c, cl.Nome).TextColor(p.ViewText).Ellipsis("…")
						sub := plural(cl.Fatture, "1 fattura", "%d fatture")
						if cl.NoteCredito > 0 {
							sub += ", " + plural(cl.NoteCredito, "1 nota di credito", "%d note di credito")
						}
						if cl.PIVA != "" {
							sub += " · " + cl.PIVA
						}
						ui.Text(c, sub).FontSize(12).TextColor(p.MutedText).Ellipsis("…")
					})
					ui.Box(c).Width(120).Height(6).Radius(3).Background(p.Separator).Children(func() {
						ui.Box(c).Width(float32(120 * max(0, min(share, 1)))).Height(6).Radius(3).Background(p.Accent)
					})
					ui.Text(c, fmt.Sprintf("%.0f%%", share*100)).Width(40).TextAlign(ui.End).TextColor(p.MutedText)
					ui.Text(c, euro(cl.Imponibile)).Width(120).TextAlign(ui.End).TextColor(p.ViewText)
				})
			}
			if len(f.Clienti) > n {
				ui.Text(c, fmt.Sprintf("e altri %d clienti", len(f.Clienti)-n)).FontSize(12).TextColor(p.MutedText)
			}
		})
	}

	// Le fatture ricevute, per confronto
	if f.Ricevute.Fatture > 0 {
		kirigo.Card(c, pc, func() {
			kirigo.Heading(c, pc, "Fatture ricevute nello stesso periodo", 3)
			ui.Text(c, fmt.Sprintf("%d fatture · imponibile %s · IVA %s · totale %s", f.Ricevute.Fatture+f.Ricevute.NoteCredito,
				euro(f.Ricevute.Imponibile), euro(f.Ricevute.Imposta), euro(f.Ricevute.Totale))).TextColor(p.ViewText)
		})
	}
	if f.Escluse > 0 {
		ui.Text(c, fmt.Sprintf("%d autofatture o integrazioni (TD16-TD23, TD27-TD29) non contano nel fatturato.", f.Escluse)).
			FontSize(12).TextColor(p.MutedText)
	}
	u.archiveNotes(c, pc, a)
	u.statusLine(c, pc)
}

// archiveNotes dice che cosa si è letto e che cosa no.
func (u *UI) archiveNotes(c *ui.Context, pc *kirigo.PageContext, a *archivio.Archivio) {
	p := pc.Palette
	s := fmt.Sprintf("Letti %d documenti da %s alle %s", len(a.Docs), a.Dir, a.Letto.Format("15:04"))
	if a.Altri > 0 {
		s += fmt.Sprintf(" · %d XML non sono fatture (ricevute SdI, metadati)", a.Altri)
	}
	if a.Doppi > 0 {
		s += fmt.Sprintf(" · %d doppioni ignorati (.xml e .p7m della stessa fattura)", a.Doppi)
	}
	ui.Text(c, s).FontSize(12).TextColor(p.MutedText).Selectable()
	if len(a.Errori) > 0 {
		kirigo.InlineMessage(c, pc, kirigo.Warning, fmt.Sprintf("%d file non si sono potuti leggere:", len(a.Errori)))
		for i, e := range a.Errori {
			if i >= 20 {
				ui.Text(c, fmt.Sprintf("…e altri %d", len(a.Errori)-20)).FontSize(12).TextColor(p.MutedText)
				break
			}
			ui.Text(c.Key(i), filepath.Base(e.Path)+": "+e.Err.Error()).FontSize(12).TextColor(p.Negative).Selectable()
		}
	}
}

// stat è un riquadro con un numero.
func (u *UI) stat(c *ui.Context, pc *kirigo.PageContext, label, value, note string, main bool) {
	p := pc.Palette
	card := kirigo.Card(c.Key(label), pc, func() {
		ui.Text(c, label).FontSize(12).TextColor(p.MutedText)
		size := float32(20)
		if main {
			size = 26
		}
		ui.Text(c, value).FontSize(size).Bold().TextColor(p.ViewText)
		if note != "" {
			ui.Text(c, note).FontSize(11).TextColor(p.MutedText)
		}
	})
	card.MinWidth(170).MinHeight(100).Grow(1).Basis(170)
	if main {
		card.Border(1, p.Accent.Alpha(0.6)).Basis(260)
	}
}

// documentiStat è la tile dei documenti emessi: il totale (IVA e bollo
// compresi), come si divide l'imponibile, le note di credito.
func (u *UI) documentiStat(c *ui.Context, pc *kirigo.PageContext, t archivio.Totali) {
	p := pc.Palette
	cassa := "cassa avvocati"
	if t.AltreCasse {
		cassa = "cassa previdenziale"
	}
	nc := "Nessuna nota di credito emessa"
	if t.NoteCredito > 0 {
		nc = plural(t.NoteCredito, "1 nota di credito emessa", "%d note di credito emesse") + ": " + euro(t.ImportoNoteCredito)
	}
	kirigo.Card(c.Key("documenti"), pc, func() {
		ui.Text(c, "Totale documenti · "+plural(t.Fatture, "1 fattura emessa", "%d fatture emesse")).FontSize(12).TextColor(p.MutedText)
		ui.Text(c, euro(t.Totale)).FontSize(26).Bold().TextColor(p.ViewText)
		ui.Text(c, "Imponibile "+euro(t.Compensi())+" · "+cassa+" "+euro(t.Cassa)+" · spese esenti "+euro(t.Esenti)).
			FontSize(12).TextColor(p.MutedText)
		ui.Text(c, nc).FontSize(12).Bold().TextColor(p.ViewText)
	}).FillWidth()
}

// bars sono le colonne del fatturato di ogni mese.
func (u *UI) bars(c *ui.Context, pc *kirigo.PageContext, f *archivio.Fatturato) {
	p := pc.Palette
	var top int64 = 1
	for _, m := range f.Mesi {
		top = max(top, m.Imponibile)
	}
	const h = 150
	ui.Row(c).Gap(6).AlignItems(ui.End).Height(h + 40).Children(func() {
		for i, m := range f.Mesi {
			frac := float32(max(m.Imponibile, 0)) / float32(top)
			col := ui.Column(c.Key(i)).Grow(1).Basis(0).MinWidth(0).Gap(4).AlignItems(ui.Center).Justify(ui.End).
				Tooltip(fmt.Sprintf("%s %d: %s, %d fatture", mesi[i], f.Anno, euro(m.Imponibile), m.Fatture))
			col.Children(func() {
				if m.Imponibile != 0 {
					ui.Text(c, compact(m.Imponibile)).FontSize(10).TextColor(p.MutedText).NoWrap()
				}
				bar := ui.Box(c).FillWidth().MaxWidth(46).Height(max(2, frac*h)).Radius(4)
				if m.Imponibile > 0 {
					bar.Background(p.Accent.Alpha(0.85))
				} else {
					bar.Background(p.Separator)
				}
				ui.Text(c, mesi[i]).FontSize(11).TextColor(p.MutedText)
			})
		}
	})
}

// compact è un importo corto per le colonne: "1,2k".
func compact(cents int64) string {
	e := float64(cents) / 100
	switch {
	case e >= 1000 || e <= -1000:
		return fattura.FormatFloat(e/1000, 0, 1) + "k"
	default:
		return fattura.FormatFloat(e, 0, 0)
	}
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// plural sceglie fra singolare e plurale ("%d" è il numero).
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return fmt.Sprintf(many, n)
}
