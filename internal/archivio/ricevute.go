package archivio

import (
	"sort"
	"time"

	"github.com/Kasull-454/fatturas-actor/internal/fattura"
)

// Chiave identifica un documento fra le letture: il cedente, il tipo, il
// numero e la data (i doppioni .xml e .p7m hanno la stessa).
func (d *Doc) Chiave() string {
	return d.Ced.Chiave() + "|" + d.Tipo + "|" + d.Num + "|" + d.Data.Format("2006-01-02")
}

// Spese sono le fatture ricevute di un anno fino a una data.
type Spese struct {
	Anno   int
	Fino   time.Time
	Totali Totali
	Mesi   [12]Totali
	// Precedente è l'anno prima fino allo stesso giorno.
	Precedente Totali
	// Fornitori, dal più grande.
	Fornitori []Cliente
}

// Spese somma le fatture ricevute dell'anno anno fino a fino (compreso),
// con le note di credito in meno, come il fatturato.
func (a *Archivio) Spese(anno int, fino time.Time) *Spese {
	s := &Spese{Anno: anno, Fino: fino}
	end := time.Date(fino.Year(), fino.Month(), fino.Day(), 23, 59, 59, 0, time.Local)
	prevEnd := end.AddDate(-1, 0, 0)
	byFor := map[string]*Cliente{}
	for _, d := range a.Docs {
		if d.Dir != Ricevuta || !d.NelFatturato() {
			continue
		}
		switch y := d.Data.Year(); {
		case y == anno && !d.Data.After(end):
			s.Totali.add(d)
			s.Mesi[d.Data.Month()-1].add(d)
			k := d.Ced.Chiave()
			f := byFor[k]
			if f == nil {
				f = &Cliente{Parte: d.Ced}
				byFor[k] = f
			}
			f.add(d)
		case y == anno-1 && !d.Data.After(prevEnd):
			s.Precedente.add(d)
		}
	}
	for _, f := range byFor {
		s.Fornitori = append(s.Fornitori, *f)
	}
	sort.Slice(s.Fornitori, func(i, j int) bool {
		if s.Fornitori[i].Totale != s.Fornitori[j].Totale {
			return s.Fornitori[i].Totale > s.Fornitori[j].Totale
		}
		return s.Fornitori[i].Nome < s.Fornitori[j].Nome
	})
	return s
}

// Scadenza è un pagamento di una fattura ricevuta.
type Scadenza struct {
	Doc      *Doc
	Data     time.Time // la scadenza; zero se la fattura non la dice
	Importo  int64     // in centesimi
	Modalita string    // MP05…
}

// Scadenze sono i pagamenti delle fatture ricevute non segnate come
// pagate (pagata dice di una fattura, per Chiave), dalla scadenza più
// vicina; quelle senza data alla fine. Le note di credito no.
func (a *Archivio) Scadenze(pagata func(*Doc) bool) []Scadenza {
	var out []Scadenza
	for _, d := range a.Docs {
		if d.Dir != Ricevuta || !d.NelFatturato() || d.Segno() < 0 || (pagata != nil && pagata(d)) {
			continue
		}
		n := 0
		for _, p := range d.B().DatiPagamento {
			for _, x := range p.DettaglioPagamento {
				imp := fattura.Cents(x.ImportoPagamento)
				if imp == 0 {
					imp = d.Totale - d.Ritenuta // l'importo manca: il dovuto
				}
				out = append(out, Scadenza{Doc: d, Data: fattura.Date(x.DataScadenzaPagamento), Importo: imp,
					Modalita: x.ModalitaPagamento})
				n++
			}
		}
		if n == 0 {
			// senza dati di pagamento: tutto il dovuto, senza data
			out = append(out, Scadenza{Doc: d, Importo: d.Totale - d.Ritenuta})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Data, out[j].Data
		switch {
		case a.IsZero() != b.IsZero():
			return b.IsZero()
		case !a.Equal(b):
			return a.Before(b)
		}
		return out[i].Doc.Num < out[j].Doc.Num
	})
	return out
}
