package pdf

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/Kasull-454/fatturas-actor/internal/fattura"
)

// Fattura fa il PDF di un corpo di una fattura elettronica, impaginato come
// il foglio di stile AssoSoftware.
func Fattura(f *fattura.FatturaElettronica, body int) ([]byte, error) {
	if body < 0 || body >= len(f.Bodies) {
		return nil, fmt.Errorf("corpo %d inesistente", body)
	}
	b := &f.Bodies[body]
	g := &b.DatiGenerali.DatiGeneraliDocumento
	h := &f.Header
	r := newRenderer(10, 10, 10, 12)
	versione := f.Versione
	if versione == "" {
		versione = h.DatiTrasmissione.FormatoTrasmissione
	}
	r.pageNumbers("Versione " + versione + " · documento di cortesia: l'originale è il file XML")
	r.addPage()

	r.boxes([]string{"Cedente/prestatore (fornitore)", "Cessionario/committente (cliente)"},
		[][][2]string{soggetto(&h.CedentePrestatore, true), soggetto(&h.CessionarioCommittente, false)}, 4)
	if rf := h.RappresentanteFiscale; rf != nil {
		r.boxes([]string{"Rappresentante fiscale"}, [][][2]string{soggetto(rf, false)}, 0)
	}
	if t := h.TerzoIntermediario; t != nil {
		label := "Terzo intermediario o soggetto emittente"
		if h.SoggettoEmittente == "CC" {
			label = "Soggetto emittente: cessionario/committente"
		}
		r.boxes([]string{label}, [][][2]string{soggetto(t, false)}, 0)
	}

	dest := h.DatiTrasmissione.CodiceDestinatario
	if h.DatiTrasmissione.PECDestinatario != "" {
		dest += " · PEC " + h.DatiTrasmissione.PECDestinatario
	}
	r.table([]col{{"Tipologia documento", 0, ""}, {"Art. 73", 16, "C"}, {"Numero documento", 38, ""},
		{"Data documento", 26, "C"}, {"Codice destinatario", 40, ""}},
		[][]string{{fattura.Desc(fattura.TipiDocumento, g.TipoDocumento), g.Art73, g.Numero, fattura.FormatDate(g.Data), dest}})

	if len(g.Causale) > 0 {
		r.table([]col{{"Causale", 0, ""}}, [][]string{{strings.Join(g.Causale, "")}})
	}
	riferimenti(r, b)

	// Dettaglio delle linee
	var rows [][]string
	for _, l := range b.DatiBeniServizi.DettaglioLinee {
		var cod []string
		for _, c := range l.CodiceArticolo {
			cod = append(cod, c.CodiceValore+" ("+c.CodiceTipo+")")
		}
		desc := l.Descrizione
		if l.DataInizioPeriodo != "" || l.DataFinePeriodo != "" {
			desc += fmt.Sprintf("\nPeriodo: %s - %s", fattura.FormatDate(l.DataInizioPeriodo), fattura.FormatDate(l.DataFinePeriodo))
		}
		if l.TipoCessionePrestazione != "" {
			desc += "\nTipo: " + map[string]string{"SC": "sconto", "PR": "premio", "AB": "abbuono", "AC": "spesa accessoria"}[l.TipoCessionePrestazione]
		}
		for _, a := range l.AltriDatiGestionali {
			v := strings.TrimSpace(strings.Join([]string{a.RiferimentoTesto, fattura.Number(a.RiferimentoNumero, 0, 8), fattura.FormatDate(a.RiferimentoData)}, " "))
			desc += "\n" + a.TipoDato + ": " + v
		}
		if l.Ritenuta == "SI" {
			desc += "\nSoggetta a ritenuta"
		}
		iva := fattura.Number(l.AliquotaIVA, 2, 2)
		if l.Natura != "" {
			iva = l.Natura
		}
		rows = append(rows, []string{strings.Join(cod, "\n"), desc, fattura.Number(l.Quantita, 2, 8),
			fattura.Number(l.PrezzoUnitario, 2, 8), l.UnitaMisura, sconti(l.ScontoMaggiorazione), iva, fattura.Number(l.PrezzoTotale, 2, 8)})
	}
	r.table([]col{{"Cod. articolo", 21, ""}, {"Descrizione", 0, ""}, {"Quantità", 17, "R"}, {"Prezzo unitario", 21, "R"},
		{"UM", 11, "C"}, {"Sconto o magg.", 21, "R"}, {"%IVA", 12, "C"}, {"Prezzo totale", 22, "R"}}, rows)

	// Casse previdenziali e ritenute
	if len(g.DatiCassaPrevidenziale) > 0 {
		var rows [][]string
		for _, c := range g.DatiCassaPrevidenziale {
			iva := fattura.Number(c.AliquotaIVA, 2, 2)
			if c.Natura != "" {
				iva = c.Natura
			}
			rows = append(rows, []string{fattura.Desc(fattura.TipiCassa, c.TipoCassa), fattura.Number(c.AlCassa, 2, 2),
				fattura.Number(c.ImponibileCassa, 2, 2), fattura.Number(c.ImportoContributoCassa, 2, 2), iva, c.Ritenuta})
		}
		r.table([]col{{"Dati della cassa previdenziale", 0, ""}, {"% contributo", 18, "R"}, {"Imponibile", 22, "R"},
			{"Importo contributo", 25, "R"}, {"%IVA", 14, "C"}, {"Ritenuta", 14, "C"}}, rows)
	}
	if len(g.DatiRitenuta) > 0 {
		var rows [][]string
		for _, rt := range g.DatiRitenuta {
			rows = append(rows, []string{fattura.Desc(fattura.TipiRitenuta, rt.TipoRitenuta), fattura.Number(rt.AliquotaRitenuta, 2, 2),
				rt.CausalePagamento, fattura.Number(rt.ImportoRitenuta, 2, 2)})
		}
		r.table([]col{{"Ritenuta", 0, ""}, {"Aliquota %", 20, "R"}, {"Causale pagamento", 30, "C"}, {"Importo", 25, "R"}}, rows)
	}

	// Riepiloghi IVA e totali
	r.title("Riepiloghi IVA e totali")
	rows = nil
	for _, rp := range b.DatiBeniServizi.DatiRiepilogo {
		var es []string
		if rp.EsigibilitaIVA != "" {
			es = append(es, fattura.Desc(fattura.Esigibilita, rp.EsigibilitaIVA))
		}
		if rp.Natura != "" {
			es = append(es, fattura.Desc(fattura.Nature, rp.Natura))
		}
		if rp.RiferimentoNormativo != "" {
			es = append(es, rp.RiferimentoNormativo)
		}
		rows = append(rows, []string{strings.Join(es, "\n"), fattura.Number(rp.AliquotaIVA, 2, 2), fattura.Number(rp.SpeseAccessorie, 2, 2),
			fattura.Number(rp.Arrotondamento, 2, 8), fattura.Number(rp.ImponibileImporto, 2, 2), fattura.Number(rp.Imposta, 2, 2)})
	}
	r.table([]col{{"Esigibilità IVA / riferimenti normativi", 0, ""}, {"%IVA", 14, "C"}, {"Spese accessorie", 25, "R"},
		{"Arr.", 14, "R"}, {"Totale imponibile", 26, "R"}, {"Totale imposta", 24, "R"}}, rows)

	bollo, sconto := "", sconti(g.ScontoMaggiorazione)
	if g.DatiBollo != nil {
		bollo = fattura.Number(g.DatiBollo.ImportoBollo, 2, 2)
		if bollo == "" && g.DatiBollo.BolloVirtuale == "SI" {
			bollo = "virtuale"
		}
	}
	totale := g.ImportoTotaleDocumento
	if totale == "" {
		var t int64
		for _, rp := range b.DatiBeniServizi.DatiRiepilogo {
			t += fattura.Cents(rp.ImponibileImporto) + fattura.Cents(rp.Imposta)
		}
		totale = fmt.Sprintf("%.2f", float64(t)/100)
	}
	r.table([]col{{"Importo bollo", 0, "R"}, {"Sconto/Maggiorazione", 0, "R"}, {"Arrotondamento", 0, "R"}, {"Valuta", 18, "C"}, {"Totale documento", 34, "R"}},
		[][]string{{bollo, sconto, fattura.Number(g.Arrotondamento, 2, 2), g.Divisa, fattura.Number(totale, 2, 2)}})

	// Netto a pagare, se ci sono ritenute
	var rit int64
	for _, rt := range g.DatiRitenuta {
		if rt.TipoRitenuta == "RT01" || rt.TipoRitenuta == "RT02" {
			rit += fattura.Cents(rt.ImportoRitenuta)
		}
	}
	if rit != 0 {
		r.table([]col{{"", 0, ""}, {"Netto a pagare", 34, "R"}}, [][]string{{"Totale documento meno le ritenute d'acconto", fattura.Euro(fattura.Cents(totale) - rit)}})
	}

	// Pagamento
	for _, p := range b.DatiPagamento {
		var rows [][]string
		for _, d := range p.DettaglioPagamento {
			var info []string
			if d.Beneficiario != "" {
				info = append(info, "Beneficiario: "+d.Beneficiario)
			}
			if d.IstitutoFinanziario != "" {
				info = append(info, d.IstitutoFinanziario)
			}
			if d.IBAN != "" {
				info = append(info, "IBAN: "+d.IBAN)
			}
			if d.ABI != "" || d.CAB != "" {
				info = append(info, "ABI "+d.ABI+" CAB "+d.CAB)
			}
			if d.BIC != "" {
				info = append(info, "BIC: "+d.BIC)
			}
			if d.CodicePagamento != "" {
				info = append(info, "Codice pagamento: "+d.CodicePagamento)
			}
			scad := fattura.FormatDate(d.DataScadenzaPagamento)
			if d.GiorniTerminiPagamento != "" {
				if scad != "" {
					scad += "\n"
				}
				scad += d.GiorniTerminiPagamento + " gg"
				if d.DataRiferimentoTerminiPagamento != "" {
					scad += " da " + fattura.FormatDate(d.DataRiferimentoTerminiPagamento)
				}
			}
			rows = append(rows, []string{fattura.Desc(fattura.ModalitaPagamento, d.ModalitaPagamento), strings.Join(info, "\n"), scad, fattura.Number(d.ImportoPagamento, 2, 2)})
		}
		r.title("Modalità di pagamento · " + fattura.Desc(fattura.CondizioniPagamento, p.CondizioniPagamento))
		r.table([]col{{"Modalità pagamento", 42, ""}, {"Dettagli", 0, ""}, {"Scadenze", 30, "C"}, {"Importo", 26, "R"}}, rows)
	}

	if len(b.Allegati) > 0 {
		var rows [][]string
		for _, a := range b.Allegati {
			rows = append(rows, []string{a.NomeAttachment, a.FormatoAttachment, a.DescrizioneAttachment})
		}
		r.title("Allegati")
		r.table([]col{{"Nome", 0, ""}, {"Formato", 20, "C"}, {"Descrizione", 0, ""}}, rows)
	}

	var buf bytes.Buffer
	if err := r.f.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// FatturaFile scrive il PDF di una fattura in out.
func FatturaFile(f *fattura.FatturaElettronica, body int, out string) error {
	data, err := Fattura(f, body)
	if err != nil {
		return err
	}
	return os.WriteFile(out, data, 0o644)
}

// soggetto sono le righe del riquadro di un cedente o di un cessionario,
// nell'ordine del foglio di stile.
func soggetto(s *fattura.Soggetto, cedente bool) [][2]string {
	a := &s.DatiAnagrafici
	var out [][2]string
	add := func(k, v string) { out = append(out, [2]string{k, strings.TrimSpace(v)}) }
	add("Identificativo fiscale ai fini IVA", a.IdFiscaleIVA.String())
	add("Codice fiscale", a.CodiceFiscale)
	if a.Anagrafica.Denominazione != "" {
		add("Denominazione", a.Anagrafica.Denominazione)
	} else {
		add("Cognome nome", strings.TrimSpace(a.Anagrafica.Titolo+" "+a.Anagrafica.Cognome+" "+a.Anagrafica.Nome))
	}
	if cedente {
		add("Regime fiscale", fattura.Desc(fattura.RegimiFiscali, a.RegimeFiscale))
		if a.AlboProfessionale != "" {
			add("Albo professionale", a.AlboProfessionale+" "+a.ProvinciaAlbo+" n. "+a.NumeroIscrizioneAlbo)
		}
	}
	addr := func(prefix string, i *fattura.Indirizzo) {
		add(prefix+"Indirizzo", i.Indirizzo+" "+i.NumeroCivico)
		comune := i.Comune
		if i.Provincia != "" {
			comune += " (" + i.Provincia + ")"
		}
		add("Comune", comune)
		add("Cap", strings.TrimSpace(i.CAP+"  Nazione: "+i.Nazione))
	}
	addr("", &s.Sede)
	if so := s.StabileOrganizzazione; so != nil {
		addr("Stabile organizzazione - ", so)
	}
	if r := s.IscrizioneREA; r != nil {
		rea := r.Ufficio + " " + r.NumeroREA
		if r.CapitaleSociale != "" {
			rea += " · Capitale sociale " + fattura.Number(r.CapitaleSociale, 2, 2)
		}
		switch r.SocioUnico {
		case "SU":
			rea += " · Socio unico"
		case "SM":
			rea += " · Più soci"
		}
		if r.StatoLiquidazione == "LS" {
			rea += " · In liquidazione"
		}
		add("Iscrizione REA", rea)
	}
	if c := s.Contatti; c != nil {
		add("Telefono", c.Telefono)
		add("Fax", c.Fax)
		add("Email", c.Email)
	}
	add("Riferimento amministrazione", s.RiferimentoAmministrazione)
	return out
}

func sconti(s []fattura.ScontoMaggiorazione) string {
	var out []string
	for _, x := range s {
		sign := "-"
		if x.Tipo == "MG" {
			sign = "+"
		}
		switch {
		case x.Percentuale != "":
			out = append(out, sign+fattura.Number(x.Percentuale, 0, 2)+"%")
		case x.Importo != "":
			out = append(out, sign+fattura.Number(x.Importo, 2, 2))
		}
	}
	return strings.Join(out, "\n")
}

// riferimenti sono gli ordini, i contratti, le convenzioni, le ricezioni,
// le fatture collegate e i DDT.
func riferimenti(r *renderer, b *fattura.Body) {
	g := &b.DatiGenerali
	var rows [][]string
	add := func(kind string, ds []fattura.DatiDocumentiCorrelati) {
		for _, d := range ds {
			var extra []string
			if d.CodiceCUP != "" {
				extra = append(extra, "CUP "+d.CodiceCUP)
			}
			if d.CodiceCIG != "" {
				extra = append(extra, "CIG "+d.CodiceCIG)
			}
			if d.CodiceCommessaConvenzione != "" {
				extra = append(extra, "Commessa "+d.CodiceCommessaConvenzione)
			}
			if d.NumItem != "" {
				extra = append(extra, "Item "+d.NumItem)
			}
			rows = append(rows, []string{kind, d.IdDocumento, fattura.FormatDate(d.Data), strings.Join(extra, " · "), strings.Join(d.RiferimentoNumeroLinea, ", ")})
		}
	}
	add("Ordine d'acquisto", g.DatiOrdineAcquisto)
	add("Contratto", g.DatiContratto)
	add("Convenzione", g.DatiConvenzione)
	add("Ricezione", g.DatiRicezione)
	add("Fattura collegata", g.DatiFattureCollegate)
	for _, d := range g.DatiDDT {
		rows = append(rows, []string{"DDT", d.NumeroDDT, fattura.FormatDate(d.DataDDT), "", strings.Join(d.RiferimentoNumeroLinea, ", ")})
	}
	if len(rows) > 0 {
		r.table([]col{{"Riferimento", 30, ""}, {"Numero", 34, ""}, {"Data", 22, "C"}, {"Codici", 0, ""}, {"Linee", 22, "C"}}, rows)
	}
}

// NomePDF è il nome del PDF di una fattura: quello del file senza .xml e
// .p7m, più il numero del corpo nei file a lotto.
func NomePDF(xmlPath string, body, bodies int) string {
	base := xmlPath
	for _, ext := range []string{".p7m", ".P7M", ".xml", ".XML"} {
		base = strings.TrimSuffix(base, ext)
	}
	if bodies > 1 {
		base += fmt.Sprintf("_%d", body+1)
	}
	return base + ".pdf"
}
