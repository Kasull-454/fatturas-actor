// Package settings sono le impostazioni di Fattura's Actor, in
// settings.json nella cartella di configurazione dell'utente
// (~/.config/fatturas-actor su Linux, %APPDATA%\fatturas-actor su Windows),
// con accanto le carte intestate e i proforma.
package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// AppID è il nome dell'app: la cartella delle impostazioni e il gruppo di
// chiyukiappsrc.
const AppID = "fatturas-actor"

// vecchioID è il nome di prima (Faktura's Actor): Migra ne sposta la
// cartella.
const vecchioID = "fakturas-actor"

// Azienda sono i dati di chi emette i proforma.
type Azienda struct {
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
	Telefono      string `json:"telefono"`
	RegimeFiscale string `json:"regime_fiscale"`
	IBAN          string `json:"iban"`
	Banca         string `json:"banca"`
}

// CartaIntestata è un foglio su cui si stampano i proforma: un PDF (la
// prima pagina) o un'immagine a pagina intera, e i margini in mm entro cui
// sta il testo.
type CartaIntestata struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
	// File è il nome del file nella cartella delle carte intestate.
	File          string  `json:"file"`
	MargineAlto   float64 `json:"margine_alto"`
	MargineBasso  float64 `json:"margine_basso"`
	MargineSx     float64 `json:"margine_sx"`
	MargineDx     float64 `json:"margine_dx"`
	MostraAzienda bool    `json:"mostra_azienda"` // stampa anche i dati dell'azienda (la carta non li ha)
}

// Settings sono le impostazioni.
type Settings struct {
	Cartella      string `json:"cartella"`
	Sottocartelle bool   `json:"sottocartelle"`
	PartitaIVA    string `json:"partita_iva"`
	// CartellaPDF è dove vanno i PDF delle fatture: vuota, accanto agli XML.
	CartellaPDF    string `json:"cartella_pdf"`
	SovrascriviPDF bool   `json:"sovrascrivi_pdf"`
	// CartellaProformaPDF è dove vanno i PDF dei proforma: vuota, Documenti.
	CartellaProformaPDF string           `json:"cartella_proforma_pdf"`
	Azienda             Azienda          `json:"azienda"`
	CarteIntestate      []CartaIntestata `json:"carte_intestate"`
	CartaPredefinita    string           `json:"carta_predefinita"`
	// ProssimoProforma è il prossimo numero per anno.
	ProssimoProforma map[string]int `json:"prossimo_proforma"`
	// Pagate sono le fatture ricevute segnate come pagate, per chiave
	// (archivio.Doc.Chiave), con il giorno in cui lo si è segnato.
	Pagate map[string]string `json:"pagate,omitempty"`
}

// Stato è quello che vale per l'app intera, qualunque dati usi (i tuoi o
// quelli di dimostrazione), in stato.json: la modalità di dimostrazione,
// la barra laterale.
type Stato struct {
	// Demo mostra i dati di dimostrazione al posto dei tuoi.
	Demo           bool `json:"demo"`
	SidebarRidotta bool `json:"sidebar_ridotta"` // solo letto: la tiene kiriGO, in chiyukiappsrc
	// Schema e Trasparenza sono le scelte di una volta (o quelle di
	// partenza, Brezza e opaca): l'app le porta in chiyukiappsrc
	// ([App][fatturas-actor] ColorScheme e Transparency), dove stanno le
	// scelte di tutte le app Chiyuki, e qui le svuota.
	Schema      string `json:"schema,omitempty"`
	Trasparenza string `json:"trasparenza,omitempty"`
}

// Default sono le impostazioni di partenza.
func Default() Settings {
	return Settings{Sottocartelle: true, Azienda: Azienda{Nazione: "IT"}}
}

// Carta è la carta intestata con quell'ID, o nil.
func (s *Settings) Carta(id string) *CartaIntestata {
	for i := range s.CarteIntestate {
		if s.CarteIntestate[i].ID == id {
			return &s.CarteIntestate[i]
		}
	}
	return nil
}

// Store legge e scrive le impostazioni. Dir vuota è la cartella di
// configurazione dell'utente.
type Store struct {
	Dir string
	mu  sync.Mutex
}

// Base è la cartella dell'app.
func (st *Store) Base() string {
	if st.Dir != "" {
		return st.Dir
	}
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, AppID)
}

// Migra sposta la cartella delle impostazioni del nome di prima in quella
// di adesso, se questa non c'è ancora. Con Dir data non fa niente.
func (st *Store) Migra() error {
	if st.Dir != "" {
		return nil
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	old, cur := filepath.Join(d, vecchioID), filepath.Join(d, AppID)
	if _, err := os.Stat(cur); err == nil {
		return nil
	}
	if _, err := os.Stat(old); err != nil {
		return nil
	}
	if err := os.Rename(old, cur); err != nil {
		return err
	}
	// i dati di dimostrazione puntano alla cartella vecchia: si rifanno
	return os.RemoveAll(filepath.Join(cur, "demo"))
}

// File è il file delle impostazioni.
func (st *Store) File() string { return filepath.Join(st.Base(), "settings.json") }

// CarteDir è la cartella delle carte intestate.
func (st *Store) CarteDir() string { return filepath.Join(st.Base(), "carte-intestate") }

// ProformaDir è la cartella dei proforma (JSON).
func (st *Store) ProformaDir() string { return filepath.Join(st.Base(), "proforma") }

// StatoFile è il file dello stato dell'app.
func (st *Store) StatoFile() string { return filepath.Join(st.Base(), "stato.json") }

// DemoDir è la cartella dei dati di dimostrazione, con le loro impostazioni.
func (st *Store) DemoDir() string { return filepath.Join(st.Base(), "demo") }

// StatoDefault è lo stato di partenza: la modalità di dimostrazione attiva,
// e da portare in chiyukiappsrc lo schema Brezza e la finestra opaca
// (uguale ovunque, anche su Windows, dove la trasparenza senza sfocatura
// non rende).
func StatoDefault() Stato { return Stato{Demo: true, Schema: "breeze", Trasparenza: "opaque"} }

// LoadStato legge lo stato; senza file, StatoDefault.
func (st *Store) LoadStato() (Stato, error) {
	data, err := os.ReadFile(st.StatoFile())
	if errors.Is(err, fs.ErrNotExist) {
		return StatoDefault(), nil
	}
	if err != nil {
		return StatoDefault(), err
	}
	// con il file, solo quello che dice: le scelte di partenza (Brezza,
	// opaca) valgono la prima volta, non ogni volta che mancano
	s := Stato{Demo: true}
	err = json.Unmarshal(data, &s)
	return s, err
}

// SaveStato scrive lo stato.
func (st *Store) SaveStato(s Stato) error { return st.write(st.StatoFile(), s) }

// Load legge le impostazioni; senza file, quelle di partenza.
func (st *Store) Load() (Settings, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	s := Default()
	data, err := os.ReadFile(st.File())
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

// Save scrive le impostazioni (prima in un file accanto, poi lo rinomina).
func (st *Store) Save(s Settings) error { return st.write(st.File(), s) }

func (st *Store) write(file string, v any) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	if err := os.MkdirAll(st.Base(), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
