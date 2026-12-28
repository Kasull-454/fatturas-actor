// Package demo sono i dati di dimostrazione: un'illustratrice inventata
// nel forfettario, con i suoi clienti, le fatture XML dall'inizio dell'anno
// scorso a oggi (emesse e ricevute, una nota di credito), una carta
// intestata e tre proforma (uno già fatturato). Stanno in una cartella loro, con le loro
// impostazioni, lontani dai dati veri.
//
// Le fatture si rifanno a ogni avvio, con le date fino a oggi; le
// impostazioni, la carta e i proforma solo la prima volta, così quello che
// si prova resta.
package demo

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/Kasull-454/fatturas-actor/internal/proforma"
	"github.com/Kasull-454/fatturas-actor/internal/settings"
)

// PIVA è la partita IVA (inventata) dell'azienda di dimostrazione.
const PIVA = "IT01234567897"

// Parte è un cedente o un cessionario.
type parte struct {
	Denominazione, Nome, Cognome string
	PIVA, CF                     string // PIVA senza IT
	Indirizzo, Civico            string
	CAP, Comune, Provincia       string
	Regime                       string
	Email, SDI                   string
}

var azienda = parte{Nome: "Laura", Cognome: "Bianchi", PIVA: "01234567897", CF: "BNCLRA85M41F205X",
	Indirizzo: "Via dei Pittori", Civico: "12", CAP: "20121", Comune: "Milano", Provincia: "MI",
	Regime: "RF19", Email: "laura.bianchi@esempio.it"}

const iban, banca = "IT60X0542811101000000123456", "Banca dell'Esempio"

// cliente è un cliente e quello che le si fa, a che prezzo.
type cliente struct {
	parte
	peso    int // quante volte più degli altri
	lavori  []lavoro
	privato bool
}

type lavoro struct {
	desc   string
	um     string
	prezzo float64
	min    int
	max    int // quantità
}

var clienti = []cliente{
	{parte: parte{Denominazione: "Alfa Esempio S.r.l.", PIVA: "09876543210", Indirizzo: "Corso Italia", Civico: "5",
		CAP: "20122", Comune: "Milano", Provincia: "MI", SDI: "M5UXCR1"}, peso: 4, lavori: []lavoro{
		{"Illustrazioni per il catalogo", "pz", 180, 2, 6},
		{"Impaginazione del catalogo", "pagine", 35, 8, 24},
		{"Revisione grafica dei materiali", "ore", 45, 4, 12}}},
	{parte: parte{Denominazione: "Bottega Prova S.n.c.", PIVA: "11223344556", Indirizzo: "Via Dante", Civico: "3",
		CAP: "40121", Comune: "Bologna", Provincia: "BO", SDI: "KRRH6B9"}, peso: 3, lavori: []lavoro{
		{"Logo e immagine coordinata", "", 950, 1, 1},
		{"Grafiche per i social", "pz", 40, 6, 20},
		{"Etichette dei prodotti", "pz", 120, 2, 5}}},
	{parte: parte{Denominazione: "Edizioni Immaginarie S.r.l.", PIVA: "22334455667", Indirizzo: "Piazza dei Libri", Civico: "1",
		CAP: "10121", Comune: "Torino", Provincia: "TO", SDI: "SUBM70N"}, peso: 3, lavori: []lavoro{
		{"Copertina illustrata", "pz", 650, 1, 2},
		{"Illustrazioni interne", "tavole", 140, 4, 14}}},
	{parte: parte{Denominazione: "Delta Fittizia S.p.A.", PIVA: "33445566778", Indirizzo: "Viale dell'Industria", Civico: "88",
		CAP: "37135", Comune: "Verona", Provincia: "VR", SDI: "T04ZHR3"}, peso: 2, lavori: []lavoro{
		{"Infografiche per la relazione annuale", "pz", 210, 3, 8},
		{"Presentazione aziendale", "slide", 25, 20, 40}}},
	{parte: parte{Denominazione: "Caffè del Corso di Esempio S.a.s.", PIVA: "44556677889", Indirizzo: "Corso Garibaldi", Civico: "21",
		CAP: "80139", Comune: "Napoli", Provincia: "NA", SDI: "0000000"}, peso: 1, lavori: []lavoro{
		{"Menù illustrato", "", 480, 1, 1},
		{"Locandine degli eventi", "pz", 60, 2, 6}}},
	{parte: parte{Nome: "Marco", Cognome: "Verdi", CF: "VRDMRC70A01H501Z", Indirizzo: "Via Appia", Civico: "100",
		CAP: "00179", Comune: "Roma", Provincia: "RM", SDI: "0000000"}, peso: 1, privato: true, lavori: []lavoro{
		{"Ritratto illustrato su commissione", "", 320, 1, 1},
		{"Partecipazioni di nozze", "pz", 4.5, 60, 150}}},
}

var fornitori = []parte{
	{Denominazione: "Telefonia Finta S.p.A.", PIVA: "55667788990", Indirizzo: "Via delle Antenne", Civico: "7",
		CAP: "20126", Comune: "Milano", Provincia: "MI", Regime: "RF01"},
	{Denominazione: "Colori e Pennelli di Prova S.r.l.", PIVA: "66778899001", Indirizzo: "Via dell'Arte", Civico: "40",
		CAP: "50122", Comune: "Firenze", Provincia: "FI", Regime: "RF01"},
}

// Prepara mette in dir i dati di dimostrazione, con le date fino a now, e
// ne dà lo Store delle impostazioni.
func Prepara(dir string, now time.Time) (*settings.Store, error) {
	st := &settings.Store{Dir: dir}
	fatture := filepath.Join(dir, "fatture")
	if err := os.RemoveAll(fatture); err != nil {
		return st, err
	}
	if err := os.MkdirAll(fatture, 0o755); err != nil {
		return st, err
	}
	for name, data := range Fatture(now) {
		if err := os.WriteFile(filepath.Join(fatture, name), []byte(data), 0o644); err != nil {
			return st, err
		}
	}
	if _, err := os.Stat(st.File()); err == nil {
		return st, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return st, err
	}
	// la prima volta: le impostazioni, la carta, i proforma
	if err := os.MkdirAll(st.CarteDir(), 0o755); err != nil {
		return st, err
	}
	const cartaID = "carta-demo"
	if err := cartaIntestata(filepath.Join(st.CarteDir(), cartaID+".pdf")); err != nil {
		return st, err
	}
	anno := fmt.Sprint(now.Year())
	s := settings.Default()
	s.Cartella = fatture
	s.PartitaIVA = PIVA
	s.CartellaPDF = filepath.Join(dir, "PDF delle fatture")
	s.CartellaProformaPDF = filepath.Join(dir, "PDF dei proforma")
	s.Azienda = settings.Azienda{Denominazione: "Laura Bianchi", PIVA: PIVA, CF: azienda.CF,
		Indirizzo: azienda.Indirizzo + " " + azienda.Civico, CAP: azienda.CAP, Comune: azienda.Comune,
		Provincia: azienda.Provincia, Nazione: "IT", Email: azienda.Email, PEC: "laura.bianchi@pec.esempio.it",
		Telefono: "02 1234567", RegimeFiscale: "RF19", IBAN: iban, Banca: banca}
	s.CarteIntestate = []settings.CartaIntestata{{ID: cartaID, Nome: "Laura Bianchi, illustrazione", File: cartaID + ".pdf",
		MargineAlto: 48, MargineBasso: 28, MargineSx: 18, MargineDx: 18}}
	s.CartaPredefinita = cartaID
	s.ProssimoProforma = map[string]int{anno: 4}
	// le ricevute di più di un mese fa sono pagate; le ultime no
	s.Pagate = map[string]string{}
	for _, d := range ricevuteDemo(now) {
		if d.data.Before(now.AddDate(0, 0, -35)) {
			key := "IT" + d.da.PIVA + "|" + d.tipo + "|" + d.numero + "|" + d.data.Format("2006-01-02")
			s.Pagate[key] = d.data.AddDate(0, 0, 20).Format("2006-01-02")
		}
	}
	pf := proforma.Store{Dir: st.ProformaDir()}
	for i, p := range proformaDemo(now) {
		p.Numero = proforma.Numero(i+1, now.Year())
		p.Carta = cartaID
		if err := pf.Save(p); err != nil {
			return st, err
		}
	}
	return st, st.Save(s)
}

func proformaDemo(now time.Time) []*proforma.Proforma {
	cl := func(c cliente) proforma.Cliente {
		return proforma.Cliente{Denominazione: c.nome(), PIVA: piva(c.PIVA), CF: c.CF,
			Indirizzo: c.Indirizzo + " " + c.Civico, CAP: c.CAP, Comune: c.Comune, Provincia: c.Provincia,
			Nazione: "IT", SDI: c.SDI}
	}
	day := func(d int) string { return now.AddDate(0, 0, -d).Format("2006-01-02") }
	mk := func(id string, d int, c cliente, causale string, righe ...proforma.Riga) *proforma.Proforma {
		t := now.AddDate(0, 0, -d)
		return &proforma.Proforma{ID: id, Data: day(d), Cliente: cl(c), Righe: righe, Causale: causale, Bollo: true,
			Pagamento: "MP05", IBAN: iban, Banca: banca, Scadenza: now.AddDate(0, 0, 30-d).Format("2006-01-02"),
			Note: "Preventivo valido 30 giorni.", Creato: t, Modificato: t}
	}
	fatto := mk("demo-0", 40, clienti[0], "Illustrazioni per il catalogo d'autunno",
		proforma.Riga{Descrizione: "Illustrazioni per il catalogo", Quantita: 4, UM: "pz", Prezzo: 180, Natura: "N2.2"})
	fatto.Fatturata = true
	return []*proforma.Proforma{
		fatto,
		mk("demo-1", 12, clienti[2], "Illustrazioni per il nuovo romanzo",
			proforma.Riga{Descrizione: "Copertina illustrata", Quantita: 1, Prezzo: 650, Natura: "N2.2"},
			proforma.Riga{Descrizione: "Illustrazioni interne", Quantita: 8, UM: "tavole", Prezzo: 140, Natura: "N2.2"}),
		mk("demo-2", 3, clienti[1], "Restyling del marchio",
			proforma.Riga{Descrizione: "Logo e immagine coordinata", Quantita: 1, Prezzo: 950, Natura: "N2.2"},
			proforma.Riga{Descrizione: "Grafiche per i social", Quantita: 12, UM: "pz", Prezzo: 40, Natura: "N2.2"}),
	}
}

// doc è una fattura da scrivere.
type doc struct {
	tipo, numero string
	data         time.Time
	da, a        parte
	righe        []riga
	causale      string
	forfettario  bool
}

type riga struct {
	desc   string
	q      float64
	um     string
	prezzo float64
	iva    float64
}

func (r riga) totale() float64 { return round2(r.q * r.prezzo) }

// Fatture sono le fatture di dimostrazione fino a now, per nome di file:
// le emesse dall'inizio dell'anno scorso, le bollette e gli acquisti.
func Fatture(now time.Time) map[string]string {
	rng := rand.New(rand.NewPCG(42, 2026))
	start := time.Date(now.Year()-1, 1, 1, 0, 0, 0, 0, time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	var pesi []int
	for i, c := range clienti {
		for range c.peso {
			pesi = append(pesi, i)
		}
	}

	var emesse []doc
	for m := start; !m.After(today); m = m.AddDate(0, 1, 0) {
		n := 3 + rng.IntN(3)
		if m.Month() == time.August {
			n = 1
		}
		for range n {
			d := m.AddDate(0, 0, rng.IntN(28))
			if d.After(today) {
				continue
			}
			c := clienti[pesi[rng.IntN(len(pesi))]]
			var rr []riga
			for i, l := range perm(rng, c.lavori, 1+rng.IntN(2)) {
				q := l.min + rng.IntN(l.max-l.min+1)
				rr = append(rr, riga{desc: l.desc, q: float64(q), um: l.um, prezzo: l.prezzo})
				if i == 0 && rng.IntN(4) == 0 {
					rr = append(rr, riga{desc: "Rimborso spese di spedizione delle stampe", q: 1, prezzo: 15})
				}
			}
			emesse = append(emesse, doc{tipo: "TD01", data: d, da: azienda, a: c.parte, righe: rr,
				causale: "Prestazione di servizi grafici", forfettario: true})
		}
	}
	sort.SliceStable(emesse, func(i, j int) bool { return emesse[i].data.Before(emesse[j].data) })
	num := map[int]int{}
	for i := range emesse {
		y := emesse[i].data.Year()
		num[y]++
		emesse[i].numero = fmt.Sprintf("%d/%d", num[y], y)
	}
	// una nota di credito, sulla prima fattura di Alfa di quest'anno
	for _, e := range emesse {
		if e.data.Year() == now.Year() && e.a.PIVA == clienti[0].PIVA && e.data.AddDate(0, 0, 10).Before(today) {
			num[now.Year()]++
			r := e.righe[0]
			r.q = math.Max(1, math.Floor(r.q/2))
			emesse = append(emesse, doc{tipo: "TD04", numero: fmt.Sprintf("NC%d/%d", num[now.Year()], now.Year()),
				data: e.data.AddDate(0, 0, 10), da: azienda, a: e.a, righe: []riga{r}, forfettario: true,
				causale: "Storno parziale della fattura n. " + e.numero + ": " + strings.ToLower(r.desc) + " non consegnate"})
			break
		}
	}

	ricevute := ricevuteDemo(now)
	out := map[string]string{}
	for i, d := range append(emesse, ricevute...) {
		out[fmt.Sprintf("IT%s_%05d.xml", d.da.PIVA, i+1)] = d.xml()
	}
	return out
}

// ricevuteDemo sono le bollette del telefono e gli acquisti di colori,
// dall'inizio dell'anno scorso a now (un generatore loro, così Prepara le
// ritrova uguali per segnare pagate le vecchie).
func ricevuteDemo(now time.Time) []doc {
	rng := rand.New(rand.NewPCG(7, 2026))
	start := time.Date(now.Year()-1, 1, 1, 0, 0, 0, 0, time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	var ricevute []doc
	for m := start; !m.After(today); m = m.AddDate(0, 1, 0) {
		d := m.AddDate(0, 0, 4)
		if d.After(today) {
			break
		}
		ricevute = append(ricevute, doc{tipo: "TD01", numero: fmt.Sprintf("TF-%d-%02d", d.Year(), d.Month()), data: d,
			da: fornitori[0], a: azienda, causale: "Bolletta del telefono e di internet",
			righe: []riga{{desc: "Canone fibra e telefono, " + mese(d), q: 1, prezzo: 28.69, iva: 22}}})
		if m.Month()%3 == 0 {
			d := m.AddDate(0, 0, 14)
			if d.After(today) {
				continue
			}
			ricevute = append(ricevute, doc{tipo: "TD01", numero: fmt.Sprintf("%d/%d", int(m.Month())*7, d.Year()), data: d,
				da: fornitori[1], a: azienda, righe: []riga{
					{desc: "Carta acquerello 300 g, blocchi A3", q: float64(2 + rng.IntN(4)), um: "pz", prezzo: 24.5, iva: 22},
					{desc: "Colori acrilici, set da 24", q: 1, um: "pz", prezzo: 58, iva: 22}}})
		}
	}

	return ricevute
}

func perm(rng *rand.Rand, l []lavoro, n int) []lavoro {
	idx := rng.Perm(len(l))
	n = min(n, len(l))
	out := make([]lavoro, n)
	for i := range n {
		out[i] = l[idx[i]]
	}
	return out
}

var mesi = []string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto", "settembre",
	"ottobre", "novembre", "dicembre"}

func mese(t time.Time) string { return mesi[t.Month()-1] + " " + fmt.Sprint(t.Year()) }

func (p parte) nome() string {
	if p.Denominazione != "" {
		return p.Denominazione
	}
	return p.Nome + " " + p.Cognome
}

func piva(s string) string {
	if s == "" {
		return ""
	}
	return "IT" + s
}

func round2(f float64) float64 { return math.Round(f*100) / 100 }

func n2(f float64) string { return fmt.Sprintf("%.2f", f) }

var esc = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")

func (p parte) xml(b *strings.Builder, tag string, cedente bool) {
	fmt.Fprintf(b, "<%s><DatiAnagrafici>", tag)
	if p.PIVA != "" {
		fmt.Fprintf(b, "<IdFiscaleIVA><IdPaese>IT</IdPaese><IdCodice>%s</IdCodice></IdFiscaleIVA>", p.PIVA)
	}
	if p.CF != "" {
		fmt.Fprintf(b, "<CodiceFiscale>%s</CodiceFiscale>", p.CF)
	}
	if p.Denominazione != "" {
		fmt.Fprintf(b, "<Anagrafica><Denominazione>%s</Denominazione></Anagrafica>", esc.Replace(p.Denominazione))
	} else {
		fmt.Fprintf(b, "<Anagrafica><Nome>%s</Nome><Cognome>%s</Cognome></Anagrafica>", esc.Replace(p.Nome), esc.Replace(p.Cognome))
	}
	if cedente {
		fmt.Fprintf(b, "<RegimeFiscale>%s</RegimeFiscale>", p.Regime)
	}
	fmt.Fprintf(b, "</DatiAnagrafici><Sede><Indirizzo>%s</Indirizzo><NumeroCivico>%s</NumeroCivico><CAP>%s</CAP>"+
		"<Comune>%s</Comune><Provincia>%s</Provincia><Nazione>IT</Nazione></Sede>",
		esc.Replace(p.Indirizzo), p.Civico, p.CAP, esc.Replace(p.Comune), p.Provincia)
	if cedente && p.Email != "" {
		fmt.Fprintf(b, "<Contatti><Email>%s</Email></Contatti>", p.Email)
	}
	fmt.Fprintf(b, "</%s>", tag)
}

func (d doc) xml() string {
	var b strings.Builder
	sdi := d.a.SDI
	if sdi == "" {
		sdi = "0000000"
	}
	id := d.da.CF
	if id == "" {
		id = d.da.PIVA
	}
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<p:FatturaElettronica versione="FPR12" xmlns:ds="http://www.w3.org/2000/09/xmldsig#" ` +
		`xmlns:p="http://ivaservizi.agenziaentrate.gov.it/docs/xsd/fatture/v1.2" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">` + "\n")
	fmt.Fprintf(&b, "<FatturaElettronicaHeader><DatiTrasmissione><IdTrasmittente><IdPaese>IT</IdPaese><IdCodice>%s</IdCodice>"+
		"</IdTrasmittente><ProgressivoInvio>%s</ProgressivoInvio><FormatoTrasmissione>FPR12</FormatoTrasmissione>"+
		"<CodiceDestinatario>%s</CodiceDestinatario></DatiTrasmissione>", id, strings.NewReplacer("/", "", "-", "").Replace(d.numero), sdi)
	d.da.xml(&b, "CedentePrestatore", true)
	d.a.xml(&b, "CessionarioCommittente", false)
	b.WriteString("</FatturaElettronicaHeader>\n")

	var imponibile, imposta float64
	riep := map[float64]float64{}
	var aliq []float64
	for _, r := range d.righe {
		if _, ok := riep[r.iva]; !ok {
			aliq = append(aliq, r.iva)
		}
		riep[r.iva] += r.totale()
		imponibile += r.totale()
	}
	for _, a := range aliq {
		imposta += round2(riep[a] * a / 100)
	}
	bollo := d.forfettario && imponibile > proforma.SogliaBollo
	totale := round2(imponibile + imposta)
	if bollo {
		totale += 2
	}
	fmt.Fprintf(&b, "<FatturaElettronicaBody><DatiGenerali><DatiGeneraliDocumento><TipoDocumento>%s</TipoDocumento>"+
		"<Divisa>EUR</Divisa><Data>%s</Data><Numero>%s</Numero>", d.tipo, d.data.Format("2006-01-02"), d.numero)
	if bollo {
		b.WriteString("<DatiBollo><BolloVirtuale>SI</BolloVirtuale><ImportoBollo>2.00</ImportoBollo></DatiBollo>")
	}
	fmt.Fprintf(&b, "<ImportoTotaleDocumento>%s</ImportoTotaleDocumento>", n2(totale))
	if d.causale != "" {
		fmt.Fprintf(&b, "<Causale>%s</Causale>", esc.Replace(d.causale))
	}
	b.WriteString("</DatiGeneraliDocumento></DatiGenerali><DatiBeniServizi>")
	natura := func(iva float64) string {
		if iva == 0 {
			return "<Natura>N2.2</Natura>"
		}
		return ""
	}
	for i, r := range d.righe {
		fmt.Fprintf(&b, "<DettaglioLinee><NumeroLinea>%d</NumeroLinea><Descrizione>%s</Descrizione><Quantita>%s</Quantita>",
			i+1, esc.Replace(r.desc), n2(r.q))
		if r.um != "" {
			fmt.Fprintf(&b, "<UnitaMisura>%s</UnitaMisura>", r.um)
		}
		fmt.Fprintf(&b, "<PrezzoUnitario>%.8f</PrezzoUnitario><PrezzoTotale>%s</PrezzoTotale><AliquotaIVA>%s</AliquotaIVA>%s</DettaglioLinee>",
			r.prezzo, n2(r.totale()), n2(r.iva), natura(r.iva))
	}
	for _, a := range aliq {
		fmt.Fprintf(&b, "<DatiRiepilogo><AliquotaIVA>%s</AliquotaIVA>%s<ImponibileImporto>%s</ImponibileImporto><Imposta>%s</Imposta>",
			n2(a), natura(a), n2(riep[a]), n2(round2(riep[a]*a/100)))
		if a == 0 {
			b.WriteString("<RiferimentoNormativo>Operazione effettuata ai sensi dell'art. 1, commi da 54 a 89, della Legge n. 190/2014 - Regime forfettario</RiferimentoNormativo>")
		} else {
			b.WriteString("<EsigibilitaIVA>I</EsigibilitaIVA>")
		}
		b.WriteString("</DatiRiepilogo>")
	}
	b.WriteString("</DatiBeniServizi>")
	if d.tipo != "TD04" {
		pag, ist := iban, banca // emessa: sul conto dell'azienda
		if d.a.PIVA == azienda.PIVA {
			pag, ist = "IT02L1234512345123456789012", "Banca Inventata" // ricevuta: su quello del fornitore
		}
		fmt.Fprintf(&b, "<DatiPagamento><CondizioniPagamento>TP02</CondizioniPagamento><DettaglioPagamento>"+
			"<ModalitaPagamento>MP05</ModalitaPagamento><DataScadenzaPagamento>%s</DataScadenzaPagamento>"+
			"<ImportoPagamento>%s</ImportoPagamento><IstitutoFinanziario>%s</IstitutoFinanziario><IBAN>%s</IBAN>"+
			"</DettaglioPagamento></DatiPagamento>", d.data.AddDate(0, 0, 30).Format("2006-01-02"), n2(totale), esc.Replace(ist), pag)
	}
	b.WriteString("</FatturaElettronicaBody>\n</p:FatturaElettronica>\n")
	return b.String()
}

// cartaIntestata disegna la carta intestata di dimostrazione: una fascia
// in alto con il nome, i dati in fondo.
func cartaIntestata(path string) error {
	p := fpdf.New("P", "mm", "A4", "")
	tr := p.UnicodeTranslatorFromDescriptor("")
	p.SetAutoPageBreak(false, 0)
	p.AddPage()
	p.SetFillColor(242, 90, 168)
	p.Rect(0, 0, 210, 6, "F")
	p.SetFillColor(123, 63, 209)
	p.Rect(0, 6, 210, 1.5, "F")
	p.SetTextColor(123, 63, 209)
	p.SetFont("Helvetica", "B", 22)
	p.SetXY(18, 16)
	p.Cell(120, 10, "Laura Bianchi")
	p.SetFont("Helvetica", "", 10)
	p.SetTextColor(110, 110, 110)
	p.SetXY(18, 27)
	p.Cell(120, 5, tr("Illustrazione · grafica editoriale · immagine coordinata"))
	p.SetFont("Helvetica", "", 8.5)
	right := []string{"Via dei Pittori 12", "20121 Milano (MI)", "laura.bianchi@esempio.it", "02 1234567"}
	for i, l := range right {
		p.SetXY(120, 15+float64(i)*4.5)
		p.CellFormat(72, 4.5, tr(l), "", 0, "R", false, 0, "")
	}
	p.SetDrawColor(242, 90, 168)
	p.SetLineWidth(0.4)
	p.Line(18, 38, 192, 38)
	p.Line(18, 280, 192, 280)
	p.SetFont("Helvetica", "", 7.5)
	p.SetXY(18, 282)
	p.CellFormat(174, 4, tr("P.IVA 01234567897 · C.F. BNCLRA85M41F205X · Regime forfettario · Dati di dimostrazione, inventati"),
		"", 0, "C", false, 0, "")
	return p.OutputFileAndClose(path)
}
