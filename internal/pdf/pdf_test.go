package pdf

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-pdf/fpdf"

	"github.com/Kasull-454/fatturas-actor/internal/fattura"
	"github.com/Kasull-454/fatturas-actor/internal/proforma"
	"github.com/Kasull-454/fatturas-actor/internal/settings"
)

func TestFattura(t *testing.T) {
	for _, name := range []string{"IT01234567890_00001.xml", "IT12345678901_FORN1.xml", "IT12345678901_FORN2.xml.p7m", "IT01234567890_LATIN.xml"} {
		f, err := fattura.Load(filepath.Join("../../testdata/archivio", name))
		if err != nil {
			t.Fatal(name, err)
		}
		data, err := Fattura(f, 0)
		if err != nil {
			t.Fatal(name, err)
		}
		if len(data) < 1000 || string(data[:5]) != "%PDF-" {
			t.Fatalf("%s: PDF di %d byte", name, len(data))
		}
		if out := os.Getenv("PDF_OUT"); out != "" {
			os.WriteFile(filepath.Join(out, NomePDF(name, 0, 1)), data, 0o644)
		}
	}
}

func testProforma() *proforma.Proforma {
	return &proforma.Proforma{Numero: "PF 3/2026", Data: "2026-12-26",
		Cliente: proforma.Cliente{Denominazione: "Alfa S.r.l.", PIVA: "IT09876543210", Indirizzo: "Corso Italia 5", CAP: "20121", Comune: "Milano", Provincia: "MI", SDI: "M5UXCR1"},
		Righe: []proforma.Riga{{Descrizione: "Sviluppo del gestionale: modulo fatturazione elettronica, con importazione degli XML e produzione dei PDF", Quantita: 20, UM: "ore", Prezzo: 50, Natura: "N2.2"},
			{Descrizione: "Formazione", Quantita: 4, UM: "ore", Prezzo: 60, Natura: "N2.2"}},
		Causale: "Sviluppo software, dicembre 2026", Rivalsa: 4, Bollo: true, Pagamento: "MP05", IBAN: "IT60X0542811101000000123456", Banca: "Banca Esempio", Scadenza: "2027-01-31",
		Note: "Grazie per la fiducia."}
}

func TestProforma(t *testing.T) {
	dir := t.TempDir()
	// una carta intestata in PDF, fatta qui
	lh := fpdf.New("P", "mm", "A4", "")
	lh.AddPage()
	lh.SetFillColor(200, 40, 90)
	lh.Rect(0, 0, 210, 28, "F")
	lh.SetFont("Helvetica", "B", 20)
	lh.SetTextColor(255, 255, 255)
	lh.Text(15, 18, "MARIO ROSSI - CONSULENZA INFORMATICA")
	lh.SetFillColor(240, 240, 240)
	lh.Rect(0, 282, 210, 15, "F")
	lh.SetFont("Helvetica", "", 8)
	lh.SetTextColor(80, 80, 80)
	lh.Text(15, 290, "Via Roma 10, 00100 Roma - P.IVA 01234567890 - mario.rossi@example.it")
	lhPath := filepath.Join(dir, "carta.pdf")
	if err := lh.OutputFileAndClose(lhPath); err != nil {
		t.Fatal(err)
	}
	az := settings.Azienda{Denominazione: "Mario Rossi", PIVA: "IT01234567890", RegimeFiscale: "RF19", Indirizzo: "Via Roma 10", CAP: "00100", Comune: "Roma", Provincia: "RM"}
	for name, carta := range map[string]Carta{
		"proforma-carta.pdf":  {Path: lhPath, Alto: 38, Basso: 22, Sx: 15, Dx: 15},
		"proforma-bianco.pdf": CartaDa(nil, ""),
	} {
		data, err := Proforma(testProforma(), az, carta)
		if err != nil {
			t.Fatal(name, err)
		}
		if out := os.Getenv("PDF_OUT"); out != "" {
			os.WriteFile(filepath.Join(out, name), data, 0o644)
		}
	}
	c := testProforma().Calcola()
	if c.Righe != 1240 || c.Rivalsa != 49.6 || c.Totale != 1291.6 || !c.BolloDovuto {
		t.Errorf("calcolo: %+v", c)
	}
}
