package demo

import (
	"testing"
	"time"

	"github.com/Kasull-454/fatturas-actor/internal/archivio"
	"github.com/Kasull-454/fatturas-actor/internal/proforma"
)

func TestPrepara(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	st, err := Prepara(dir, now)
	if err != nil {
		t.Fatal(err)
	}
	s, err := st.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := archivio.Leggi(s.Cartella, true, s.PartitaIVA)
	if len(a.Errori) > 0 {
		t.Fatalf("errori: %v", a.Errori)
	}
	f := a.Fatturato(now.Year(), now)
	t.Logf("%d documenti; %d: %d fatture, imponibile %d, %d clienti, %d ricevute", len(a.Docs), now.Year(),
		f.Totali.Fatture, f.Totali.Imponibile, len(f.Clienti), f.Ricevute.Fatture)
	if f.Totali.Fatture < 20 || len(f.Clienti) < 4 || f.Ricevute.Fatture < 12 || !f.Forfettario {
		t.Fatalf("pochi dati: %+v", f.Totali)
	}
	// sotto la soglia, ma non di troppo
	if f.Totali.Imponibile < 30_000_00 || f.Totali.Imponibile > 85_000_00 {
		t.Errorf("imponibile %d", f.Totali.Imponibile)
	}
	l, err := (proforma.Store{Dir: st.ProformaDir()}).List()
	if err != nil || len(l) != 3 {
		t.Fatalf("proforma %d %v", len(l), err)
	}
	if s.Carta(s.CartaPredefinita) == nil {
		t.Fatal("niente carta")
	}
	// la seconda volta le fatture si rifanno, le impostazioni restano
	s.Azienda.Telefono = "333"
	if err := st.Save(s); err != nil {
		t.Fatal(err)
	}
	if _, err := Prepara(dir, now.AddDate(0, 0, 1)); err != nil {
		t.Fatal(err)
	}
	s2, _ := st.Load()
	if s2.Azienda.Telefono != "333" {
		t.Error("impostazioni rifatte")
	}
}
