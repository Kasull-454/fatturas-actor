package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/archivio"
	"github.com/Kasull-454/fatturas-actor/internal/fattura"
	"github.com/Kasull-454/fatturas-actor/internal/icone"
)

// ricevuteState è lo stato della scheda delle fatture ricevute.
type ricevuteState struct {
	anno  int
	query string
	tutte bool // tutte le scadenze, non solo le prime
	limit int
}

// scadenzeBrevi sono le scadenze che si vedono senza "Mostra tutte".
const scadenzeBrevi = 8

func (u *UI) ricevutePage() *kirigo.Page {
	return &kirigo.Page{Title: "Fatture ricevute", Key: "ricevute",
		Actions: []kirigo.Action{
			{Text: "Rileggi", Icon: icone.Aggiorna, Do: u.Reload},
			{Text: "Scegli la cartella", Icon: icone.Cartella, Do: u.chooseArchive},
		},
		Content: u.ricevuteContent}
}

// pagata dice se una fattura ricevuta è segnata come pagata.
func (u *UI) pagata(d *archivio.Doc) bool {
	_, ok := u.S.Pagate[d.Chiave()]
	return ok
}

// setPagata segna (o toglie) il pagamento di una fattura ricevuta.
func (u *UI) setPagata(d *archivio.Doc, on bool) {
	if u.S.Pagate == nil {
		u.S.Pagate = map[string]string{}
	}
	if on {
		u.S.Pagate[d.Chiave()] = u.Now().Format("2006-01-02")
	} else {
		delete(u.S.Pagate, d.Chiave())
	}
	u.save()
	u.invalidate()
}

// oggi è la mezzanotte di oggi.
func (u *UI) oggi() time.Time {
	n := u.Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.Local)
}

// daPagare sono le scadenze aperte: quante, quanto, e quante e quanto già
// scadute.
func (u *UI) daPagare(a *archivio.Archivio) (sc []archivio.Scadenza, tot, scaduto int64, nScadute int) {
	sc = a.Scadenze(u.pagata)
	oggi := u.oggi()
	for _, s := range sc {
		tot += s.Importo
		if !s.Data.IsZero() && s.Data.Before(oggi) {
			scaduto += s.Importo
			nScadute++
		}
	}
	return sc, tot, scaduto, nScadute
}

// ricevuteSub è il sottotitolo della voce nella barra laterale.
func (u *UI) ricevuteSub(a *archivio.Archivio) string {
	sc, _, _, n := u.daPagare(a)
	switch {
	case n > 0:
		return plural(n, "1 scaduta", "%d scadute")
	case len(sc) > 0:
		return plural(len(sc), "1 da pagare", "%d da pagare")
	}
	return "tutto pagato"
}

func (u *UI) ricevuteContent(c *ui.Context, pc *kirigo.PageContext) {
	if u.noArchive(c, pc) {
		return
	}
	a := u.Archivio()
	p := pc.Palette
	st := &u.ricev
	if st.anno == 0 {
		st.anno = u.Now().Year()
	}
	fino := u.Now()
	if st.anno < fino.Year() {
		fino = time.Date(st.anno, 12, 31, 0, 0, 0, 0, time.Local)
	}
	s := a.Spese(st.anno, fino)

	ui.Row(c).Gap(10).AlignItems(ui.Center).Wrap().Children(func() {
		kirigo.Heading(c, pc, "Spese "+itoa(st.anno), 1)
		anni := a.Anni()
		if !containsInt(anni, st.anno) {
			anni = append([]int{st.anno}, anni...)
		}
		opts := make([]string, len(anni))
		for i, y := range anni {
			opts[i] = itoa(y)
		}
		sel := itoa(st.anno)
		if ui.Select(c, &sel, opts).Label("Anno delle ricevute").Width(100).Changed() {
			if y, err := strconv.Atoi(sel); err == nil {
				st.anno = y
			}
		}
		ui.Spacer(c)
		ui.Text(c, "fatture ricevute fino al "+fino.Format("02-01-2006")).TextColor(p.MutedText)
	})

	// i numeri
	ui.Row(c).Gap(12).Wrap().AlignItems(ui.Stretch).Children(func() {
		delta := "nessuna fattura ricevuta l'anno prima nello stesso periodo"
		if s.Precedente.Imponibile != 0 {
			d := float64(s.Totali.Imponibile-s.Precedente.Imponibile) / float64(abs(s.Precedente.Imponibile)) * 100
			delta = fmt.Sprintf("%+.1f%% sull'anno prima (%s)", d, euro(s.Precedente.Imponibile))
		}
		u.stat(c, pc, "Spese (imponibile)", euro(s.Totali.Imponibile), delta, true)
		u.stat(c, pc, "IVA sugli acquisti", euro(s.Totali.Imposta), "", false)
		nc := plural(s.Totali.Fatture, "1 fattura", "%d fatture")
		if s.Totali.NoteCredito > 0 {
			nc += ", " + plural(s.Totali.NoteCredito, "1 nota di credito", "%d note di credito")
		}
		u.stat(c, pc, "Totale documenti", euro(s.Totali.Totale), nc, false)
	})

	u.scadenzeCard(c, pc, a)
	u.fornitoriCard(c, pc, s)
	u.ricevuteList(c, pc, a)
	u.statusLine(c, pc)
}

// scadenzeCard sono i pagamenti da fare, dal più vicino, con "Pagata".
func (u *UI) scadenzeCard(c *ui.Context, pc *kirigo.PageContext, a *archivio.Archivio) {
	p := pc.Palette
	sc, tot, scaduto, nScadute := u.daPagare(a)
	oggi := u.oggi()
	kirigo.Card(c.Key("scadenze"), pc, func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			kirigo.Heading(c, pc, "Da pagare", 3).Grow(1)
			if len(sc) > 0 {
				ui.Text(c, euro(tot)).Bold().TextColor(p.ViewText)
			}
		})
		if len(sc) == 0 {
			ui.Text(c, "Nessun pagamento aperto: le fatture ricevute sono tutte segnate come pagate.").TextColor(p.MutedText)
			return
		}
		note := plural(len(sc), "1 pagamento aperto", "%d pagamenti aperti")
		if nScadute > 0 {
			note += " · " + plural(nScadute, "1 scaduto", "%d scaduti") + " per " + euro(scaduto)
		}
		ui.Text(c, note+". Segna \"Pagata\" quando l'hai pagata: vale per tutta la fattura.").FontSize(12).TextColor(p.MutedText)
		n := len(sc)
		if !u.ricev.tutte {
			n = min(n, scadenzeBrevi)
		}
		for i, s := range sc[:n] {
			d := s.Doc
			ui.Row(c.Key(d.Chiave()+"#"+itoa(i))).Gap(10).AlignItems(ui.Center).Padding(3, 0).Wrap().Children(func() {
				quando, col := "senza scadenza", p.MutedText
				switch {
				case s.Data.IsZero():
				case s.Data.Before(oggi):
					quando, col = "scaduta il "+s.Data.Format("02-01-2006"), p.Negative
				case s.Data.Equal(oggi):
					quando, col = "scade oggi", p.Neutral
				default:
					quando = "entro il " + s.Data.Format("02-01-2006")
				}
				ui.Text(c, quando).Width(150).FontSize(12.5).TextColor(col)
				ui.Column(c).Grow(1).Shrink(1).MinWidth(160).Children(func() {
					ui.Text(c, d.Ced.Nome).TextColor(p.ViewText).Ellipsis("…")
					sub := "n. " + d.Num + " del " + d.Data.Format("02-01-2006")
					if m, ok := fattura.ModalitaPagamento[s.Modalita]; ok {
						sub += " · " + m
					}
					ui.Text(c, sub).FontSize(12).TextColor(p.MutedText).Ellipsis("…")
				})
				ui.Text(c, euro(s.Importo)).Width(110).TextAlign(ui.End).TextColor(p.ViewText)
				if ui.Button(c, "Pagata").Label("Segna pagata la fattura " + d.Num + " di " + d.Ced.Nome).Clicked() {
					u.setPagata(d, true)
				}
			})
		}
		if len(sc) > scadenzeBrevi {
			label := fmt.Sprintf("Mostra tutte (%d)", len(sc))
			if u.ricev.tutte {
				label = "Mostra solo le prime"
			}
			if ui.Button(c, label).Clicked() {
				u.ricev.tutte = !u.ricev.tutte
			}
		}
	})
}

// fornitoriCard sono i fornitori dell'anno, dal più grande.
func (u *UI) fornitoriCard(c *ui.Context, pc *kirigo.PageContext, s *archivio.Spese) {
	if len(s.Fornitori) == 0 {
		return
	}
	p := pc.Palette
	kirigo.Card(c.Key("fornitori"), pc, func() {
		kirigo.Heading(c, pc, "Fornitori", 3)
		n := min(len(s.Fornitori), 12)
		for i, f := range s.Fornitori[:n] {
			share := 0.0
			if s.Totali.Totale != 0 {
				share = float64(f.Totale) / float64(s.Totali.Totale)
			}
			ui.Row(c.Key(i)).Gap(10).AlignItems(ui.Center).Padding(3, 0).Children(func() {
				ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
					ui.Text(c, f.Nome).TextColor(p.ViewText).Ellipsis("…")
					sub := plural(f.Fatture, "1 fattura", "%d fatture") + " · IVA " + euro(f.Imposta)
					if f.PIVA != "" {
						sub += " · " + f.PIVA
					}
					ui.Text(c, sub).FontSize(12).TextColor(p.MutedText).Ellipsis("…")
				})
				ui.Box(c).Width(120).Height(6).Radius(3).Background(p.Separator).Children(func() {
					ui.Box(c).Width(float32(120 * max(0, min(share, 1)))).Height(6).Radius(3).Background(p.Accent)
				})
				ui.Text(c, fmt.Sprintf("%.0f%%", share*100)).Width(40).TextAlign(ui.End).TextColor(p.MutedText)
				ui.Text(c, euro(f.Totale)).Width(120).TextAlign(ui.End).TextColor(p.ViewText)
			})
		}
		if len(s.Fornitori) > n {
			ui.Text(c, fmt.Sprintf("e altri %d fornitori", len(s.Fornitori)-n)).FontSize(12).TextColor(p.MutedText)
		}
	})
}

// ricevuteList è l'elenco delle fatture ricevute dell'anno, con la
// ricerca; il dettaglio si apre accanto, come nelle Fatture.
func (u *UI) ricevuteList(c *ui.Context, pc *kirigo.PageContext, a *archivio.Archivio) {
	p := pc.Palette
	st := &u.ricev
	if st.limit == 0 {
		st.limit = pageSize
	}
	q := strings.ToLower(strings.TrimSpace(st.query))
	var docs []*archivio.Doc
	for _, d := range a.Docs {
		if d.Dir != archivio.Ricevuta || d.Data.Year() != st.anno {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(d.Num+" "+d.Ced.Nome+" "+d.Ced.PIVA+" "+d.Data.Format("02-01-2006")), q) {
			continue
		}
		docs = append(docs, d)
	}
	kirigo.Heading(c, pc, "Elenco", 3)
	ui.SearchField(c, &st.query).Placeholder("Cerca numero, fornitore, P.IVA…").Label("Cerca fra le ricevute").FillWidth()
	if len(docs) == 0 {
		ui.Text(c, "Nessuna fattura ricevuta nel "+itoa(st.anno)+" con questo filtro.").TextColor(p.MutedText)
		return
	}
	compact := pc.Width < 760
	n := min(len(docs), st.limit)
	for i, d := range docs[:n] {
		ui.Row(c.Key(d.Path + "#" + itoa(d.Body))).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() { u.docRow(c, pc, d, i, compact) })
			ui.Box(c).Width(70).Children(func() {
				if u.pagata(d) {
					iconText(c, p, icone.Pagata, "Pagata", p.Positive)
				}
			})
		})
	}
	if len(docs) > n {
		ui.Row(c).Justify(ui.Center).Padding(8, 0).Children(func() {
			if ui.Button(c, fmt.Sprintf("Mostra altre (%d nascoste)", len(docs)-n)).Clicked() {
				st.limit += pageSize
			}
		})
	}
}
