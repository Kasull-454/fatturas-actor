package archivio

import (
	"sort"
	"time"
)

// SogliaForfettario è il limite di ricavi e compensi del regime forfettario
// (L. 190/2014, c. 54, dal 2023), in centesimi.
const SogliaForfettario = 85_000_00

// Totali sono le somme di un gruppo di fatture, in centesimi, con le note
// di credito in negativo.
type Totali struct {
	Imponibile, Imposta, Totale int64
	Fatture, NoteCredito        int
	// Cassa e Esenti sono le parti dell'imponibile per la cassa
	// previdenziale e le spese esenti ex art. 15; AltreCasse dice se c'è
	// una cassa che non è la Cassa Forense.
	Cassa, Esenti int64
	AltreCasse    bool
	// ImportoNoteCredito è il totale delle note di credito, in positivo.
	ImportoNoteCredito int64
}

// Compensi è l'imponibile senza la cassa e le spese esenti.
func (t Totali) Compensi() int64 { return t.Imponibile - t.Cassa - t.Esenti }

func (t *Totali) add(d *Doc) {
	s := d.Segno()
	t.Imponibile += s * d.Imponibile
	t.Imposta += s * d.Imposta
	t.Totale += s * d.Totale
	t.Cassa += s * d.Cassa
	t.Esenti += s * d.Esenti
	if d.Cassa != 0 && !d.CassaForense {
		t.AltreCasse = true
	}
	if d.Tipo == "TD04" {
		t.NoteCredito++
		t.ImportoNoteCredito += d.Totale
	} else {
		t.Fatture++
	}
}

// Cliente è un cliente con il suo fatturato.
type Cliente struct {
	Parte
	Totali
}

// Fatturato è il fatturato di un anno fino a una data.
type Fatturato struct {
	Anno   int
	Fino   time.Time // compresa
	Totali Totali
	Mesi   [12]Totali
	// Precedente è l'anno prima fino allo stesso giorno, per confronto.
	Precedente Totali
	// UltimiDodici sono i 12 mesi fino a Fino.
	UltimiDodici Totali
	Clienti      []Cliente
	Ricevute     Totali // le fatture ricevute nello stesso periodo
	Escluse      int    // autofatture e integrazioni, fuori dal fatturato
	Forfettario  bool   // l'azienda è nel regime forfettario (RF19)
}

// Fatturato fa i conti delle fatture emesse nell'anno, fino a fino
// (compreso): per un anno passato si passa il 31 dicembre.
func (a *Archivio) Fatturato(anno int, fino time.Time) *Fatturato {
	f := &Fatturato{Anno: anno, Fino: fino}
	start := time.Date(anno, 1, 1, 0, 0, 0, 0, time.Local)
	end := time.Date(fino.Year(), fino.Month(), fino.Day(), 23, 59, 59, 0, time.Local)
	prevStart := start.AddDate(-1, 0, 0)
	prevEnd := end.AddDate(-1, 0, 0)
	twelveStart := end.AddDate(-1, 0, 0)
	clienti := map[string]*Cliente{}
	for _, d := range a.Docs {
		in := !d.Data.Before(start) && !d.Data.After(end)
		if d.Dir == Ricevuta && in && d.NelFatturato() {
			f.Ricevute.add(d)
			continue
		}
		if d.Dir != Emessa {
			continue
		}
		if !d.NelFatturato() {
			if in {
				f.Escluse++
			}
			continue
		}
		if d.Regime == "RF19" {
			f.Forfettario = true
		}
		if !d.Data.Before(prevStart) && !d.Data.After(prevEnd) {
			f.Precedente.add(d)
		}
		if d.Data.After(twelveStart) && !d.Data.After(end) {
			f.UltimiDodici.add(d)
		}
		if !in {
			continue
		}
		f.Totali.add(d)
		f.Mesi[d.Data.Month()-1].add(d)
		k := d.Cess.Chiave()
		c := clienti[k]
		if c == nil {
			c = &Cliente{Parte: d.Cess}
			clienti[k] = c
		}
		c.add(d)
	}
	for _, c := range clienti {
		f.Clienti = append(f.Clienti, *c)
	}
	sort.Slice(f.Clienti, func(i, j int) bool { return f.Clienti[i].Imponibile > f.Clienti[j].Imponibile })
	return f
}

// Clienti sono i clienti delle fatture emesse (il più recente per primo),
// con l'ultima anagrafica completa: per i proforma.
func (a *Archivio) ClientiNoti() []*Doc {
	seen := map[string]bool{}
	var out []*Doc
	for _, d := range a.Docs { // già dal più recente
		if d.Dir != Emessa {
			continue
		}
		k := d.Cess.Chiave()
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, d)
	}
	return out
}
