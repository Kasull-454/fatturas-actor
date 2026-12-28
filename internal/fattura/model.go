// Package fattura legge le fatture elettroniche italiane (FatturaPA,
// tracciati FPR12 e FPA12, versione 1.2.x), anche firmate (.p7m).
//
// I nomi dei campi sono quelli delle specifiche tecniche dell'Agenzia delle
// Entrate, così il codice si legge accanto al tracciato. I valori restano
// stringhe come nell'XML: gli importi si leggono con Cents o Float.
package fattura

import "encoding/xml"

// FatturaElettronica è il documento: un'intestazione e uno o più corpi
// (un file "a lotto" ha più fatture dello stesso cedente allo stesso
// cessionario).
type FatturaElettronica struct {
	XMLName  xml.Name
	Versione string `xml:"versione,attr"`
	Header   Header `xml:"FatturaElettronicaHeader"`
	Bodies   []Body `xml:"FatturaElettronicaBody"`
}

type Header struct {
	DatiTrasmissione       DatiTrasmissione
	CedentePrestatore      Soggetto
	RappresentanteFiscale  *Soggetto
	CessionarioCommittente Soggetto
	TerzoIntermediario     *Soggetto `xml:"TerzoIntermediarioOSoggettoEmittente"`
	SoggettoEmittente      string
}

type DatiTrasmissione struct {
	IdTrasmittente      IdFiscale
	ProgressivoInvio    string
	FormatoTrasmissione string
	CodiceDestinatario  string
	PECDestinatario     string
}

type IdFiscale struct {
	IdPaese  string
	IdCodice string
}

// String è "IT01234567890", vuoto se manca il codice.
func (i *IdFiscale) String() string {
	if i == nil || i.IdCodice == "" {
		return ""
	}
	return i.IdPaese + i.IdCodice
}

type Anagrafica struct {
	Denominazione string
	Nome          string
	Cognome       string
	Titolo        string
	CodEORI       string
}

// Nome è la denominazione, o nome e cognome.
func (a Anagrafica) NomeCompleto() string {
	if a.Denominazione != "" {
		return a.Denominazione
	}
	s := a.Nome
	if a.Cognome != "" {
		if s != "" {
			s += " "
		}
		s += a.Cognome
	}
	return s
}

type DatiAnagrafici struct {
	IdFiscaleIVA         *IdFiscale
	CodiceFiscale        string
	Anagrafica           Anagrafica
	AlboProfessionale    string
	ProvinciaAlbo        string
	NumeroIscrizioneAlbo string
	DataIscrizioneAlbo   string
	RegimeFiscale        string
}

type Indirizzo struct {
	Indirizzo    string
	NumeroCivico string
	CAP          string
	Comune       string
	Provincia    string
	Nazione      string
}

type IscrizioneREA struct {
	Ufficio           string
	NumeroREA         string
	CapitaleSociale   string
	SocioUnico        string
	StatoLiquidazione string
}

type Contatti struct {
	Telefono string
	Fax      string
	Email    string
}

// Soggetto è il cedente, il cessionario o un rappresentante: i blocchi
// hanno quasi gli stessi campi, e quelli che mancano restano vuoti.
type Soggetto struct {
	DatiAnagrafici             DatiAnagrafici
	Sede                       Indirizzo
	StabileOrganizzazione      *Indirizzo
	IscrizioneREA              *IscrizioneREA
	Contatti                   *Contatti
	RiferimentoAmministrazione string
}

// Nome è la denominazione del soggetto.
func (s *Soggetto) Nome() string { return s.DatiAnagrafici.Anagrafica.NomeCompleto() }

// PIVA è la partita IVA con il paese ("IT01234567890").
func (s *Soggetto) PIVA() string { return s.DatiAnagrafici.IdFiscaleIVA.String() }

// Body è una fattura.
type Body struct {
	DatiGenerali    DatiGenerali
	DatiBeniServizi DatiBeniServizi
	DatiVeicoli     *struct {
		Data           string
		TotalePercorso string
	}
	DatiPagamento []DatiPagamento
	Allegati      []Allegato
}

type DatiGenerali struct {
	DatiGeneraliDocumento DatiGeneraliDocumento
	DatiOrdineAcquisto    []DatiDocumentiCorrelati
	DatiContratto         []DatiDocumentiCorrelati
	DatiConvenzione       []DatiDocumentiCorrelati
	DatiRicezione         []DatiDocumentiCorrelati
	DatiFattureCollegate  []DatiDocumentiCorrelati
	DatiSAL               []struct{ RiferimentoFase string }
	DatiDDT               []DatiDDT
	DatiTrasporto         *DatiTrasporto
	FatturaPrincipale     *struct {
		NumeroFatturaPrincipale string
		DataFatturaPrincipale   string
	}
}

type DatiGeneraliDocumento struct {
	TipoDocumento          string
	Divisa                 string
	Data                   string
	Numero                 string
	DatiRitenuta           []DatiRitenuta
	DatiBollo              *DatiBollo
	DatiCassaPrevidenziale []DatiCassaPrevidenziale
	ScontoMaggiorazione    []ScontoMaggiorazione
	ImportoTotaleDocumento string
	Arrotondamento         string
	Causale                []string
	Art73                  string
}

type DatiRitenuta struct {
	TipoRitenuta     string
	ImportoRitenuta  string
	AliquotaRitenuta string
	CausalePagamento string
}

type DatiBollo struct {
	BolloVirtuale string
	ImportoBollo  string
}

type DatiCassaPrevidenziale struct {
	TipoCassa                  string
	AlCassa                    string
	ImportoContributoCassa     string
	ImponibileCassa            string
	AliquotaIVA                string
	Ritenuta                   string
	Natura                     string
	RiferimentoAmministrazione string
}

type ScontoMaggiorazione struct {
	Tipo        string
	Percentuale string
	Importo     string
}

type DatiDocumentiCorrelati struct {
	RiferimentoNumeroLinea    []string
	IdDocumento               string
	Data                      string
	NumItem                   string
	CodiceCommessaConvenzione string
	CodiceCUP                 string
	CodiceCIG                 string
}

type DatiDDT struct {
	NumeroDDT              string
	DataDDT                string
	RiferimentoNumeroLinea []string
}

type DatiTrasporto struct {
	MezzoTrasporto    string
	CausaleTrasporto  string
	NumeroColli       string
	Descrizione       string
	UnitaMisuraPeso   string
	PesoLordo         string
	PesoNetto         string
	DataOraRitiro     string
	DataInizioTrasp   string `xml:"DataInizioTrasporto"`
	TipoResa          string
	DataOraConsegna   string
	IndirizzoResa     *Indirizzo
	DatiAnagraficiVet *DatiAnagrafici `xml:"DatiAnagraficiVettore"`
}

type DatiBeniServizi struct {
	DettaglioLinee []Linea
	DatiRiepilogo  []Riepilogo
}

type CodiceArticolo struct {
	CodiceTipo   string
	CodiceValore string
}

type AltriDatiGestionali struct {
	TipoDato          string
	RiferimentoTesto  string
	RiferimentoNumero string
	RiferimentoData   string
}

type Linea struct {
	NumeroLinea             string
	TipoCessionePrestazione string
	CodiceArticolo          []CodiceArticolo
	Descrizione             string
	Quantita                string
	UnitaMisura             string
	DataInizioPeriodo       string
	DataFinePeriodo         string
	PrezzoUnitario          string
	ScontoMaggiorazione     []ScontoMaggiorazione
	PrezzoTotale            string
	AliquotaIVA             string
	Ritenuta                string
	Natura                  string
	RiferimentoAmmin        string `xml:"RiferimentoAmministrazione"`
	AltriDatiGestionali     []AltriDatiGestionali
}

type Riepilogo struct {
	AliquotaIVA          string
	Natura               string
	SpeseAccessorie      string
	Arrotondamento       string
	ImponibileImporto    string
	Imposta              string
	EsigibilitaIVA       string
	RiferimentoNormativo string
}

type DatiPagamento struct {
	CondizioniPagamento string
	DettaglioPagamento  []DettaglioPagamento
}

type DettaglioPagamento struct {
	Beneficiario                    string
	ModalitaPagamento               string
	DataRiferimentoTerminiPagamento string
	GiorniTerminiPagamento          string
	DataScadenzaPagamento           string
	ImportoPagamento                string
	CodUfficioPostale               string
	CognomeQuietanzante             string
	NomeQuietanzante                string
	CFQuietanzante                  string
	TitoloQuietanzante              string
	IstitutoFinanziario             string
	IBAN                            string
	ABI                             string
	CAB                             string
	BIC                             string
	ScontoPagamentoAnticipato       string
	DataLimitePagamentoAnticipato   string
	PenalitaPagamentiRitardati      string
	DataDecorrenzaPenale            string
	CodicePagamento                 string
}

type Allegato struct {
	NomeAttachment        string
	AlgoritmoCompressione string
	FormatoAttachment     string
	DescrizioneAttachment string
	Attachment            string
}
