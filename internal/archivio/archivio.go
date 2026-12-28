// Package archivio legge una cartella di fatture elettroniche e ne fa i
// conti: le fatture emesse e ricevute, il fatturato per anno, mese e
// cliente.
package archivio

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Kasull-454/fatturas-actor/internal/fattura"
)

// Direzione dice se una fattura è emessa (il cedente è l'azienda) o
// ricevuta (il cessionario è l'azienda).
type Direzione int

const (
	Altra Direzione = iota
	Emessa
	Ricevuta
)

func (d Direzione) String() string {
	switch d {
	case Emessa:
		return "Emessa"
	case Ricevuta:
		return "Ricevuta"
	}
	return "Altra"
}

// Parte è un cedente o un cessionario, in breve.
type Parte struct {
	Nome, PIVA, CF string
}

// Chiave identifica la parte: la partita IVA, se no il codice fiscale, se no
// il nome.
func (p Parte) Chiave() string {
	switch {
	case p.PIVA != "":
		return p.PIVA
	case p.CF != "":
		return "CF:" + p.CF
	}
	return "N:" + strings.ToLower(p.Nome)
}

// Doc è una fattura dell'archivio: un corpo di un file.
type Doc struct {
	Path   string
	Body   int // l'indice del corpo nel file (i file a lotto ne hanno più d'uno)
	F      *fattura.FatturaElettronica
	Tipo   string
	Num    string
	Data   time.Time
	Ced    Parte
	Cess   Parte
	Dir    Direzione
	Regime string
	// In centesimi, come nell'XML (una nota di credito ha importi positivi).
	Imponibile, Imposta, Totale int64
	// Ritenuta è la somma delle ritenute, Bollo l'importo del bollo.
	Ritenuta, Bollo int64
	// Cassa è il contributo delle casse previdenziali (dentro l'imponibile
	// del riepilogo), CassaForense se sono tutte della Cassa Forense (TC01);
	// Esenti le spese senza IVA ex art. 15 (natura N1), anche loro nel
	// riepilogo.
	Cassa, Esenti int64
	CassaForense  bool
}

// B è il corpo della fattura.
func (d *Doc) B() *fattura.Body { return &d.F.Bodies[d.Body] }

// Segno è -1 per le note di credito, che tolgono dal fatturato.
func (d *Doc) Segno() int64 {
	if d.Tipo == "TD04" {
		return -1
	}
	return 1
}

// NelFatturato dice se il documento conta nel fatturato: fatture,
// parcelle, acconti, note di credito e di debito, fatture differite. Le
// autofatture e le integrazioni (TD16-TD23, TD27-TD29) no.
func (d *Doc) NelFatturato() bool {
	switch d.Tipo {
	case "TD01", "TD02", "TD03", "TD04", "TD05", "TD06", "TD24", "TD25", "TD26":
		return true
	}
	return false
}

// Controparte è il cliente di una fattura emessa, il fornitore di una
// ricevuta.
func (d *Doc) Controparte() Parte {
	if d.Dir == Ricevuta {
		return d.Ced
	}
	return d.Cess
}

// Errore è un file che non si è potuto leggere.
type Errore struct {
	Path string
	Err  error
}

// Archivio è quello che c'è in una cartella.
type Archivio struct {
	Dir     string
	Docs    []*Doc
	Errori  []Errore
	Altri   int // XML che non sono fatture (ricevute SdI, metadati)
	Doppi   int // fatture presenti due volte (.xml e .xml.p7m)
	PIVA    string
	Azienda Parte
	Letto   time.Time
}

// IsFattura dice se il nome di un file può essere una fattura.
func IsFattura(name string) bool {
	n := strings.ToLower(name)
	return strings.HasSuffix(n, ".xml") || strings.HasSuffix(n, ".p7m")
}

// Leggi legge la cartella (con le sottocartelle se sotto). piva è la
// partita IVA dell'azienda, con o senza "IT": se vuota è quella del cedente
// più frequente.
func Leggi(dir string, sotto bool, piva string) *Archivio {
	a := &Archivio{Dir: dir, Letto: time.Now()}
	var paths []string
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() {
			if p != dir && (!sotto || strings.HasPrefix(e.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if IsFattura(e.Name()) {
			paths = append(paths, p)
		}
		return nil
	})
	sort.Strings(paths)
	seen := map[string]bool{}
	for _, p := range paths {
		f, err := fattura.Load(p)
		if err == fattura.ErrNonFattura {
			a.Altri++
			continue
		}
		if err != nil {
			a.Errori = append(a.Errori, Errore{p, err})
			continue
		}
		for i := range f.Bodies {
			d := newDoc(p, f, i)
			k := d.Ced.Chiave() + "|" + d.Tipo + "|" + d.Num + "|" + d.Data.Format("2006-01-02")
			if seen[k] {
				a.Doppi++
				continue
			}
			seen[k] = true
			a.Docs = append(a.Docs, d)
		}
	}
	sort.SliceStable(a.Docs, func(i, j int) bool {
		if !a.Docs[i].Data.Equal(a.Docs[j].Data) {
			return a.Docs[i].Data.After(a.Docs[j].Data)
		}
		return a.Docs[i].Num > a.Docs[j].Num
	})
	a.SetPIVA(piva)
	return a
}

// SetPIVA ridà la direzione delle fatture per l'azienda con quella partita
// IVA (vuota: il cedente più frequente).
func (a *Archivio) SetPIVA(piva string) {
	piva = NormPIVA(piva)
	if piva == "" {
		piva = a.cedentePiuFrequente()
	}
	a.PIVA = piva
	a.Azienda = Parte{}
	for _, d := range a.Docs {
		switch {
		case piva != "" && (NormPIVA(d.Ced.PIVA) == piva || d.Ced.CF == strings.TrimPrefix(piva, "IT")):
			d.Dir = Emessa
			if a.Azienda.Nome == "" { // le fatture sono dalla più recente
				a.Azienda = d.Ced
			}
		case piva != "" && (NormPIVA(d.Cess.PIVA) == piva || d.Cess.CF == strings.TrimPrefix(piva, "IT")):
			d.Dir = Ricevuta
			if a.Azienda.Nome == "" {
				a.Azienda = d.Cess
			}
		default:
			d.Dir = Altra
		}
	}
}

// NormPIVA è la partita IVA in maiuscolo, senza spazi, con "IT" davanti se
// sono solo cifre.
func NormPIVA(s string) string {
	s = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
	if s == "" {
		return ""
	}
	if s[0] >= '0' && s[0] <= '9' {
		s = "IT" + s
	}
	return s
}

func (a *Archivio) cedentePiuFrequente() string {
	n := map[string]int{}
	best, bestN := "", 0
	for _, d := range a.Docs {
		k := NormPIVA(d.Ced.PIVA)
		if k == "" {
			continue
		}
		n[k]++
		if n[k] > bestN {
			best, bestN = k, n[k]
		}
	}
	return best
}

func parte(s *fattura.Soggetto) Parte {
	return Parte{Nome: s.Nome(), PIVA: s.PIVA(), CF: s.DatiAnagrafici.CodiceFiscale}
}

func newDoc(path string, f *fattura.FatturaElettronica, i int) *Doc {
	b := &f.Bodies[i]
	g := &b.DatiGenerali.DatiGeneraliDocumento
	d := &Doc{Path: path, Body: i, F: f, Tipo: g.TipoDocumento, Num: g.Numero, Data: fattura.Date(g.Data),
		Ced: parte(&f.Header.CedentePrestatore), Cess: parte(&f.Header.CessionarioCommittente),
		Regime: f.Header.CedentePrestatore.DatiAnagrafici.RegimeFiscale}
	for _, r := range b.DatiBeniServizi.DatiRiepilogo {
		d.Imponibile += fattura.Cents(r.ImponibileImporto)
		d.Imposta += fattura.Cents(r.Imposta)
		if r.Natura == "N1" {
			d.Esenti += fattura.Cents(r.ImponibileImporto)
		}
	}
	d.CassaForense = len(g.DatiCassaPrevidenziale) > 0
	for _, c := range g.DatiCassaPrevidenziale {
		d.Cassa += fattura.Cents(c.ImportoContributoCassa)
		d.CassaForense = d.CassaForense && c.TipoCassa == "TC01"
	}
	for _, r := range g.DatiRitenuta {
		d.Ritenuta += fattura.Cents(r.ImportoRitenuta)
	}
	if g.DatiBollo != nil {
		d.Bollo = fattura.Cents(g.DatiBollo.ImportoBollo)
	}
	if g.ImportoTotaleDocumento != "" {
		d.Totale = fattura.Cents(g.ImportoTotaleDocumento)
	} else {
		d.Totale = d.Imponibile + d.Imposta + d.Bollo + fattura.Cents(g.Arrotondamento)
	}
	return d
}

// Anni sono gli anni delle fatture, dal più recente.
func (a *Archivio) Anni() []int {
	seen := map[int]bool{}
	var out []int
	for _, d := range a.Docs {
		if y := d.Data.Year(); !d.Data.IsZero() && !seen[y] {
			seen[y] = true
			out = append(out, y)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(out)))
	return out
}

// Esiste dice se il file c'è ancora.
func Esiste(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
