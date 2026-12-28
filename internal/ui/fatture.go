package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/archivio"
	"github.com/Kasull-454/fatturas-actor/internal/fattura"
	"github.com/Kasull-454/fatturas-actor/internal/icone"
	"github.com/Kasull-454/fatturas-actor/internal/pdf"
)

const pageSize = 150

// fattureState è il filtro dell'elenco.
type fattureState struct {
	query string
	dir   int    // 0 emesse, 1 ricevute, 2 tutte
	anno  string // "" tutti
	limit int
}

var direzioni = []string{"Emesse", "Ricevute", "Tutte"}

func (u *UI) fatturePage() *kirigo.Page {
	return &kirigo.Page{Title: "Fatture", Key: "fatture",
		Actions: []kirigo.Action{
			{Text: "Crea i PDF", Icon: icone.Esporta, Do: u.allPDF},
			{Text: "Rileggi", Icon: icone.Aggiorna, Do: u.Reload},
		},
		Content: u.fattureContent}
}

// filtered sono le fatture che il filtro lascia.
func (u *UI) filtered(a *archivio.Archivio) []*archivio.Doc {
	q := strings.ToLower(strings.TrimSpace(u.fatture.query))
	var out []*archivio.Doc
	for _, d := range a.Docs {
		switch u.fatture.dir {
		case 0:
			if d.Dir != archivio.Emessa {
				continue
			}
		case 1:
			if d.Dir != archivio.Ricevuta {
				continue
			}
		}
		if u.fatture.anno != "" && itoa(d.Data.Year()) != u.fatture.anno {
			continue
		}
		if q != "" {
			cp := d.Controparte()
			hay := strings.ToLower(d.Num + " " + cp.Nome + " " + cp.PIVA + " " + filepath.Base(d.Path) + " " + d.Data.Format("02-01-2006"))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, d)
	}
	return out
}

func (u *UI) fattureContent(c *ui.Context, pc *kirigo.PageContext) {
	if u.noArchive(c, pc) {
		return
	}
	a := u.Archivio()
	p := pc.Palette
	ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
		ui.SearchField(c, &u.fatture.query).Placeholder("Cerca numero, cliente, P.IVA…").Label("Cerca fra le fatture").Grow(1).MinWidth(200)
		ui.Segmented(c, &u.fatture.dir, direzioni...).Label("Direzione")
		opts := []string{"Tutti gli anni"}
		for _, y := range a.Anni() {
			opts = append(opts, itoa(y))
		}
		sel := u.fatture.anno
		if sel == "" {
			sel = opts[0]
		}
		if ui.Select(c, &sel, opts).Label("Anno").Width(150).Changed() {
			if sel == opts[0] {
				sel = ""
			}
			u.fatture.anno = sel
			u.fatture.limit = pageSize
		}
	})
	docs := u.filtered(a)
	var imp, tot int64
	for _, d := range docs {
		imp += d.Segno() * d.Imponibile
		tot += d.Segno() * d.Totale
	}
	ui.Text(c, fmt.Sprintf("%d documenti · imponibile %s · totale %s", len(docs), euro(imp), euro(tot))).FontSize(12).TextColor(p.MutedText)
	u.statusLine(c, pc)
	if len(docs) == 0 {
		kirigo.PlaceholderMessage(c, pc, icone.Cerca, "Nessuna fattura", "Nessun documento corrisponde al filtro.")
		return
	}
	compact := pc.Width < 760
	// intestazione
	ui.Row(c).Gap(10).Padding(0, 10).Hidden(compact).Children(func() {
		for _, h := range []struct {
			t string
			w float32
		}{{"Data", 82}, {"Numero", 110}, {"Tipo", 90}, {"Cliente o fornitore", 0}, {"Imponibile", 110}, {"Totale", 110}, {"PDF", 30}} {
			t := ui.Text(c.Key(h.t), h.t).FontSize(11).Bold().TextColor(p.MutedText)
			if h.w == 0 {
				t.Grow(1)
			} else {
				t.Width(h.w)
			}
			if h.t == "Imponibile" || h.t == "Totale" {
				t.TextAlign(ui.End)
			}
		}
	})
	n := min(len(docs), u.fatture.limit)
	for i, d := range docs[:n] {
		u.docRow(c.Key(d.Path+"#"+itoa(d.Body)), pc, d, i, compact)
	}
	if len(docs) > n {
		ui.Row(c).Justify(ui.Center).Padding(8, 0).Children(func() {
			if ui.Button(c, fmt.Sprintf("Mostra altri (%d nascosti)", len(docs)-n)).Clicked() {
				u.fatture.limit += pageSize
			}
		})
	}
}

// tipoBreve è il tipo di documento in una parola.
func tipoBreve(t string) string {
	switch t {
	case "TD01", "TD24", "TD25", "TD26":
		return "Fattura"
	case "TD02", "TD03":
		return "Acconto"
	case "TD04":
		return "Nota credito"
	case "TD05":
		return "Nota debito"
	case "TD06":
		return "Parcella"
	}
	return t
}

func (u *UI) docRow(c *ui.Context, pc *kirigo.PageContext, d *archivio.Doc, i int, compact bool) {
	p := pc.Palette
	row := ui.ButtonBase(c).Padding(6, 10).Radius(pc.Style.ButtonRadius).Cursor(ui.CursorPointer).
		Label("Fattura " + d.Num)
	if i%2 == 1 {
		row.Background(p.Separator.Alpha(0.18))
	}
	if row.Hovered() {
		row.Background(p.Hover.Alpha(0.3))
	}
	row.Children(func() {
		if compact {
			// su due righe: cliente e totale, poi numero, data e tipo
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				ui.Row(c).Gap(8).Children(func() {
					ui.Text(c, d.Controparte().Nome).Grow(1).Shrink(1).MinWidth(0).Ellipsis("…").TextColor(p.ViewText)
					ui.Text(c, euro(d.Segno()*d.Totale)).NoWrap().TextColor(p.ViewText)
				})
				sub := ui.Text(c, d.Num+" · "+d.Data.Format("02-01-2006")+" · "+tipoBreve(d.Tipo)).FontSize(12).Ellipsis("…")
				if d.Tipo == "TD04" {
					sub.TextColor(p.Negative)
				} else {
					sub.TextColor(p.MutedText)
				}
			})
			return
		}
		ui.Row(c).Gap(10).AlignItems(ui.Center).FillWidth().Children(func() {
			ui.Text(c, d.Data.Format("02-01-2006")).Width(82).TextColor(p.ViewText)
			ui.Text(c, d.Num).Width(110).TextColor(p.ViewText).Ellipsis("…")
			tipo := ui.Text(c, tipoBreve(d.Tipo)).Width(90).Ellipsis("…").Tooltip(fattura.Desc(fattura.TipiDocumento, d.Tipo))
			if d.Tipo == "TD04" {
				tipo.TextColor(p.Negative)
			} else {
				tipo.TextColor(p.MutedText)
			}
			cp := d.Controparte()
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, cp.Nome).TextColor(p.ViewText).Ellipsis("…")
				if u.fatture.dir == 2 {
					ui.Text(c, d.Dir.String()).FontSize(11).TextColor(p.MutedText)
				}
			})
			ui.Text(c, euro(d.Segno()*d.Imponibile)).Width(110).TextAlign(ui.End).TextColor(p.ViewText)
			ui.Text(c, euro(d.Segno()*d.Totale)).Width(110).TextAlign(ui.End).TextColor(p.ViewText)
			ui.Box(c).Width(30).Children(func() {
				if exists(u.pdfPath(d)) {
					if svg := kirigo.Icon(icone.PDF, 16); svg != nil {
						ui.Icon(c, svg).Size(16, 16).TextColor(p.Positive).Tooltip("Il PDF c'è già")
					}
				}
			})
		})
	})
	if row.Clicked() {
		u.App.Pages.PopTo(0)
		u.App.Pages.Push(u.detailPage(d))
	}
}

// pdfPath è dove va il PDF di una fattura.
func (u *UI) pdfPath(d *archivio.Doc) string {
	name := pdf.NomePDF(d.Path, d.Body, len(d.F.Bodies))
	if u.S.CartellaPDF != "" {
		return filepath.Join(u.S.CartellaPDF, filepath.Base(name))
	}
	return name
}

// makePDF fa il PDF di una fattura.
func (u *UI) makePDF(d *archivio.Doc) (string, error) {
	out := u.pdfPath(d)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	return out, pdf.FatturaFile(d.F, d.Body, out)
}

// allPDF fa i PDF delle fatture dell'elenco (quelli che mancano, o tutti se
// le impostazioni dicono di sovrascrivere), in background.
func (u *UI) allPDF() {
	a := u.Archivio()
	if a == nil || u.busy != "" {
		return
	}
	docs := u.filtered(a)
	over := u.S.SovrascriviPDF
	u.busy = fmt.Sprintf("Creazione dei PDF di %d fatture…", len(docs))
	u.status = ""
	run := func() {
		var made, skipped int
		var errs []string
		for _, d := range docs {
			if !over && exists(u.pdfPath(d)) {
				skipped++
				continue
			}
			if _, err := u.makePDF(d); err != nil {
				errs = append(errs, filepath.Base(d.Path)+": "+err.Error())
				continue
			}
			made++
		}
		u.post(func() {
			u.busy = ""
			msg := fmt.Sprintf("Creati %d PDF", made)
			if skipped > 0 {
				msg += fmt.Sprintf(", %d c'erano già", skipped)
			}
			if u.S.CartellaPDF != "" {
				msg += " in " + u.S.CartellaPDF
			} else {
				msg += " accanto agli XML"
			}
			if len(errs) > 0 {
				msg += fmt.Sprintf(". %d non riusciti: %s", len(errs), strings.Join(errs[:min(3, len(errs))], "; "))
			}
			u.setStatus(msg+".", len(errs) > 0)
		})
	}
	if u.Sync {
		run()
		return
	}
	go run()
}

// detailPage è una fattura: i dati, le righe, i totali e i PDF.
func (u *UI) detailPage(d *archivio.Doc) *kirigo.Page {
	b := d.B()
	g := &b.DatiGenerali.DatiGeneraliDocumento
	var made string
	var makeErr error
	return &kirigo.Page{Title: tipoBreve(d.Tipo) + " " + d.Num, Key: "doc-" + d.Path + "#" + itoa(d.Body),
		Actions: []kirigo.Action{{Text: "Chiudi vista laterale", Icon: icone.Chiudi, Do: func() { u.App.Pages.PopTo(0); u.invalidate() }}},
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			p := pc.Palette
			kirigo.Heading(c, pc, fattura.Desc(fattura.TipiDocumento, d.Tipo), 2)
			ui.Text(c, fmt.Sprintf("N. %s del %s · %s", d.Num, fattura.FormatDate(g.Data), d.Dir)).TextColor(p.MutedText)
			pdfOut := u.pdfPath(d)
			ui.Row(c).Gap(8).Wrap().Children(func() {
				if ui.PrimaryButton(c, "Crea il PDF").Clicked() {
					made, makeErr = u.makePDF(d)
					if makeErr == nil {
						u.openPath(made)
					}
				}
				if exists(pdfOut) {
					if ui.Button(c, "Apri il PDF").Clicked() {
						u.openPath(pdfOut)
					}
				}
				if ui.Button(c, "Mostra nella cartella").Clicked() {
					u.showInFolder(d.Path)
				}
				if d.Dir == archivio.Emessa && ui.Button(c, "Nuovo proforma per il cliente").Clicked() {
					u.newProforma(d)
				}
				if d.Dir == archivio.Ricevuta {
					on := u.pagata(d)
					if ui.Checkbox(c, &on, "Pagata").Changed() {
						u.setPagata(d, on)
					}
				}
			})
			switch {
			case makeErr != nil:
				kirigo.InlineMessage(c, pc, kirigo.Error, "PDF non creato: "+makeErr.Error())
			case made != "":
				kirigo.InlineMessage(c, pc, kirigo.Positive, "Creato "+made)
			}
			ced, cess := &d.F.Header.CedentePrestatore, &d.F.Header.CessionarioCommittente
			ui.Row(c).Gap(10).Wrap().Children(func() {
				party := func(title string, s *fattura.Soggetto) {
					kirigo.Card(c.Key(title), pc, func() {
						ui.Text(c, title).FontSize(11).TextColor(p.MutedText)
						ui.Text(c, s.Nome()).Bold().TextColor(p.ViewText)
						if v := s.PIVA(); v != "" {
							ui.Text(c, "P.IVA "+v).FontSize(12).TextColor(p.ViewText)
						}
						if v := s.DatiAnagrafici.CodiceFiscale; v != "" {
							ui.Text(c, "C.F. "+v).FontSize(12).TextColor(p.ViewText)
						}
						sd := s.Sede
						ui.Text(c, strings.TrimSpace(sd.Indirizzo+" "+sd.NumeroCivico)+", "+sd.CAP+" "+sd.Comune+" "+sd.Provincia).FontSize(12).TextColor(p.MutedText)
					}).Grow(1).Basis(240)
				}
				party("Cedente/prestatore", ced)
				party("Cessionario/committente", cess)
			})
			if len(g.Causale) > 0 {
				ui.Text(c, strings.Join(g.Causale, "")).TextColor(p.ViewText).Selectable()
			}
			kirigo.Card(c, pc, func() {
				kirigo.Heading(c, pc, "Righe", 4)
				for i, l := range b.DatiBeniServizi.DettaglioLinee {
					ui.Row(c.Key(i)).Gap(10).AlignItems(ui.Start).Padding(2, 0).Children(func() {
						ui.Text(c, l.Descrizione).Grow(1).Shrink(1).MinWidth(0).TextColor(p.ViewText)
						q := fattura.Number(l.Quantita, 0, 8)
						if q != "" {
							q += " " + l.UnitaMisura + " × "
						}
						ui.Text(c, q+fattura.Number(l.PrezzoUnitario, 2, 8)).FontSize(12).TextColor(p.MutedText).NoWrap()
						iva := fattura.Number(l.AliquotaIVA, 0, 2) + "%"
						if l.Natura != "" {
							iva = l.Natura
						}
						ui.Text(c, iva).Width(44).FontSize(12).TextColor(p.MutedText)
						ui.Text(c, fattura.Number(l.PrezzoTotale, 2, 8)).Width(90).TextAlign(ui.End).TextColor(p.ViewText)
					})
				}
			})
			kirigo.Card(c, pc, func() {
				line := func(k, v string, bold bool) {
					ui.Row(c.Key(k)).Children(func() {
						ui.Text(c, k).Grow(1).TextColor(p.MutedText)
						t := ui.Text(c, v).TextColor(p.ViewText)
						if bold {
							t.Bold()
						}
					})
				}
				line("Imponibile", euro(d.Imponibile), false)
				line("IVA", euro(d.Imposta), false)
				if d.Bollo != 0 {
					line("Bollo", euro(d.Bollo), false)
				}
				line("Totale documento", euro(d.Totale), true)
				if d.Ritenuta != 0 {
					line("Ritenute", "-"+euro(d.Ritenuta), false)
				}
				for i, dp := range b.DatiPagamento {
					for j, x := range dp.DettaglioPagamento {
						s := fattura.Desc(fattura.ModalitaPagamento, x.ModalitaPagamento)
						if x.DataScadenzaPagamento != "" {
							s += " · scadenza " + fattura.FormatDate(x.DataScadenzaPagamento)
						}
						if x.IBAN != "" {
							s += " · " + x.IBAN
						}
						ui.Text(c.Key(fmt.Sprint("pay", i, j)), s).FontSize(12).TextColor(p.MutedText).Selectable()
					}
				}
			})
			if len(b.Allegati) > 0 {
				kirigo.Card(c, pc, func() {
					kirigo.Heading(c, pc, "Allegati", 4)
					for i, al := range b.Allegati {
						ui.Row(c.Key(i)).Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Text(c, al.NomeAttachment).Grow(1).TextColor(p.ViewText)
							if ui.Button(c, "Salva accanto all'XML").Clicked() {
								out, err := saveAttachment(d.Path, al)
								if err != nil {
									u.setStatus("Allegato non salvato: "+err.Error(), true)
								} else {
									u.setStatus("Salvato "+out, false)
								}
							}
						})
					}
				})
			}
			ui.Text(c, d.Path).FontSize(11).TextColor(p.MutedText).Selectable()
			u.statusLine(c, pc)
		}}
}
