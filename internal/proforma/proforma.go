// Package proforma sono le fatture proforma: documenti non fiscali che
// anticipano una fattura, con i calcoli di IVA, rivalsa INPS, ritenuta
// d'acconto e bollo, salvati come JSON.
package proforma

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Cliente è il destinatario.
type Cliente struct {
	Denominazione string `json:"denominazione"`
	PIVA          string `json:"piva"`
	CF            string `json:"cf"`
	Indirizzo     string `json:"indirizzo"`
	CAP           string `json:"cap"`
	Comune        string `json:"comune"`
	Provincia     string `json:"provincia"`
	Nazione       string `json:"nazione"`
	Email         string `json:"email"`
	PEC           string `json:"pec"`
	SDI           string `json:"sdi"`
}

// Riga è una riga del dettaglio.
type Riga struct {
	Descrizione string  `json:"descrizione"`
	Quantita    float64 `json:"quantita"`
	UM          string  `json:"um"`
	Prezzo      float64 `json:"prezzo"`
	IVA         float64 `json:"iva"`    // aliquota %
	Natura      string  `json:"natura"` // per IVA 0 (N2.2, N4…)
}

// Totale è quantità per prezzo, arrotondato al centesimo.
func (r Riga) Totale() float64 {
	q := r.Quantita
	if q == 0 {
		q = 1
	}
	return round2(q * r.Prezzo)
}

// Proforma è un proforma.
type Proforma struct {
	ID       string  `json:"id"`
	Numero   string  `json:"numero"`
	Data     string  `json:"data"` // AAAA-MM-GG
	Cliente  Cliente `json:"cliente"`
	Righe    []Riga  `json:"righe"`
	Causale  string  `json:"causale"`
	Note     string  `json:"note"`
	Rivalsa  float64 `json:"rivalsa_inps"` // % (4 per la gestione separata)
	Ritenuta float64 `json:"ritenuta"`     // % (20 per i professionisti)
	// Bollo aggiunge i 2 € dell'imposta di bollo (righe esenti sopra
	// 77,47 €).
	Bollo      bool      `json:"bollo"`
	Pagamento  string    `json:"pagamento"` // MP05…
	IBAN       string    `json:"iban"`
	Banca      string    `json:"banca"`
	Scadenza   string    `json:"scadenza"`
	Carta      string    `json:"carta"` // l'ID della carta intestata
	Creato     time.Time `json:"creato"`
	Modificato time.Time `json:"modificato"`
	// Fatturata lo segna come già fatturato a mano, quando la fattura non
	// si trova da sola (cliente o importo diversi).
	Fatturata bool `json:"fatturata"`
	// PDF è l'ultimo PDF fatto.
	PDF string `json:"pdf"`
}

// SogliaBollo: sopra questo importo di operazioni senza IVA va il bollo da
// 2 €.
const SogliaBollo = 77.47

// ImportoBollo è l'imposta di bollo sulle fatture.
const ImportoBollo = 2.0

// Aliquota è una riga del riepilogo IVA.
type Aliquota struct {
	IVA        float64
	Natura     string
	Imponibile float64
	Imposta    float64
}

// Calcolo sono i totali di un proforma.
type Calcolo struct {
	Righe      float64 // somma delle righe
	Rivalsa    float64
	Imponibile float64 // righe + rivalsa
	Riepilogo  []Aliquota
	Imposta    float64
	Bollo      float64
	Totale     float64 // imponibile + IVA + bollo
	Ritenuta   float64
	Netto      float64 // totale - ritenuta: quanto si paga
	// BolloDovuto dice se le righe senza IVA superano la soglia del bollo.
	BolloDovuto bool
}

// Calcola fa i conti. La rivalsa INPS ha l'aliquota IVA (o la natura) della
// prima riga, ed è soggetta a ritenuta come i compensi.
func (p *Proforma) Calcola() Calcolo {
	var c Calcolo
	type key struct {
		iva float64
		nat string
	}
	sums := map[key]float64{}
	var order []key
	add := func(k key, v float64) {
		if _, ok := sums[k]; !ok {
			order = append(order, k)
		}
		sums[k] += v
	}
	for _, r := range p.Righe {
		if strings.TrimSpace(r.Descrizione) == "" && r.Prezzo == 0 {
			continue
		}
		t := r.Totale()
		c.Righe += t
		k := key{r.IVA, ""}
		if r.IVA == 0 {
			k.nat = r.Natura
		}
		add(k, t)
	}
	c.Righe = round2(c.Righe)
	if p.Rivalsa != 0 {
		c.Rivalsa = round2(c.Righe * p.Rivalsa / 100)
		k := key{}
		if len(order) > 0 {
			k = order[0]
		}
		add(k, c.Rivalsa)
	}
	c.Imponibile = round2(c.Righe + c.Rivalsa)
	var esente float64
	for _, k := range order {
		a := Aliquota{IVA: k.iva, Natura: k.nat, Imponibile: round2(sums[k])}
		a.Imposta = round2(a.Imponibile * k.iva / 100)
		c.Imposta += a.Imposta
		if k.iva == 0 {
			esente += a.Imponibile
		}
		c.Riepilogo = append(c.Riepilogo, a)
	}
	c.Imposta = round2(c.Imposta)
	c.BolloDovuto = esente > SogliaBollo
	if p.Bollo {
		c.Bollo = ImportoBollo
	}
	c.Totale = round2(c.Imponibile + c.Imposta + c.Bollo)
	if p.Ritenuta != 0 {
		c.Ritenuta = round2(c.Imponibile * p.Ritenuta / 100)
	}
	c.Netto = round2(c.Totale - c.Ritenuta)
	return c
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// Store sono i proforma salvati in una cartella, uno per file.
type Store struct{ Dir string }

func (s Store) path(id string) string { return filepath.Join(s.Dir, id+".json") }

// List dà i proforma, dal più recente.
func (s Store) List() ([]*Proforma, error) {
	ents, err := os.ReadDir(s.Dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []*Proforma
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.Dir, e.Name()))
		if err != nil {
			continue
		}
		var p Proforma
		if json.Unmarshal(data, &p) == nil {
			out = append(out, &p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Data != out[j].Data {
			return out[i].Data > out[j].Data
		}
		return out[i].Numero > out[j].Numero
	})
	return out, nil
}

// Save salva un proforma (gli dà un ID se non ce l'ha).
func (s Store) Save(p *Proforma) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("pf-%d", time.Now().UnixNano())
		p.Creato = time.Now()
	}
	p.Modificato = time.Now()
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(p.ID), data, 0o644)
}

// Delete toglie un proforma.
func (s Store) Delete(id string) error { return os.Remove(s.path(id)) }

// Numero è il numero di un proforma: "PF 3/2026".
func Numero(n, anno int) string { return fmt.Sprintf("PF %d/%d", n, anno) }
