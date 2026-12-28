package ui

import (
	"math"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/archivio"
	"github.com/Kasull-454/fatturas-actor/internal/fattura"
	"github.com/Kasull-454/fatturas-actor/internal/proforma"
)

// Fatturabile è quello che i proforma di un anno dicono ancora da
// fatturare.
type Fatturabile struct {
	Proforma int   // i proforma dell'anno
	Mancanti int   // quelli senza fattura
	Importo  int64 // il loro imponibile, in centesimi
	// Fatturati sono gli ID dei proforma che hanno la loro fattura (o
	// segnati a mano).
	Fatturati map[string]bool
}

// fatturabile confronta i proforma con le fatture emesse: un proforma è
// fatturato se è segnato così, o se c'è una fattura emessa allo stesso
// cliente, dalla sua data in poi, con lo stesso imponibile (al centesimo).
// Ogni fattura vale per un proforma solo. Conta i proforma dell'anno anno;
// anno 0 tutti.
func fatturabile(pfs []*proforma.Proforma, a *archivio.Archivio, anno int) Fatturabile {
	f := Fatturabile{Fatturati: map[string]bool{}}
	byDate := append([]*proforma.Proforma(nil), pfs...)
	sort.SliceStable(byDate, func(i, j int) bool { return byDate[i].Data < byDate[j].Data })
	used := map[*archivio.Doc]bool{}
	for _, p := range byDate {
		data := fattura.Date(p.Data)
		imp := cents(p.Calcola().Imponibile)
		ok := p.Fatturata
		if !ok && a != nil {
			for _, d := range a.Docs {
				if used[d] || d.Dir != archivio.Emessa || d.Segno() < 0 || d.Data.Before(data) ||
					d.Imponibile != imp || !stessoCliente(p.Cliente, d.Cess) {
					continue
				}
				used[d], ok = true, true
				break
			}
		}
		if ok {
			f.Fatturati[p.ID] = true
		}
		if anno != 0 && data.Year() != anno {
			continue
		}
		f.Proforma++
		if !ok {
			f.Mancanti++
			f.Importo += imp
		}
	}
	return f
}

func cents(v float64) int64 { return int64(math.Round(v * 100)) }

// stessoCliente dice se il cliente del proforma è il cessionario della
// fattura: la partita IVA, se no il codice fiscale, se no il nome.
func stessoCliente(c proforma.Cliente, p archivio.Parte) bool {
	if a, b := archivio.NormPIVA(c.PIVA), archivio.NormPIVA(p.PIVA); a != "" && b != "" {
		return a == b
	}
	if a, b := strings.ToUpper(strings.TrimSpace(c.CF)), strings.ToUpper(strings.TrimSpace(p.CF)); a != "" && b != "" {
		return a == b
	}
	return strings.EqualFold(strings.Join(strings.Fields(c.Denominazione), " "), strings.Join(strings.Fields(p.Nome), " "))
}

// fatturabileStat è la tile accanto al fatturato: le fatture che mancano
// ai proforma, quanto c'è ancora da fatturare e il fatturato quando
// saranno fatte. Senza proforma dell'anno non c'è.
func (u *UI) fatturabileStat(c *ui.Context, pc *kirigo.PageContext, fatturato int64) {
	fb := fatturabile(u.pfs, u.Archivio(), u.anno)
	if fb.Proforma == 0 {
		return
	}
	p := pc.Palette
	mancanti := plural(fb.Mancanti, "1 fattura mancante", "%d fatture mancanti")
	valore, totale := euro(fb.Importo), euro(fatturato+fb.Importo)
	if fb.Mancanti == 0 {
		mancanti, valore, totale = "0 fatture mancanti", "In pari", "in pari"
	}
	card := kirigo.Card(c.Key("ulteriore-fatturabile"), pc, func() {
		ui.Text(c, "Ulteriore fatturabile").FontSize(12).TextColor(p.MutedText)
		ui.Text(c, valore).FontSize(26).Bold().TextColor(p.ViewText)
		ui.Text(c, mancanti).FontSize(11).TextColor(p.MutedText)
		ui.Text(c, "Fatturato totale in pari: "+totale).FontSize(11).TextColor(p.MutedText)
	})
	card.MinWidth(170).MinHeight(100).Grow(1).Basis(260)
	if fb.Mancanti > 0 {
		card.Border(1, p.Neutral.Alpha(0.6))
	}
}

// statoProforma è la parola accanto a un proforma dell'elenco.
func statoProforma(fatturato bool, p kirigo.Palette) (string, ui.Color) {
	if fatturato {
		return "Fatturato", p.Positive
	}
	return "Da fatturare", p.Neutral
}
