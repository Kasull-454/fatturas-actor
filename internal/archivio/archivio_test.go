package archivio

import (
	"testing"
	"time"

	"github.com/Kasull-454/fatturas-actor/internal/fattura"
)

const dir = "../../testdata/archivio"

func TestLeggi(t *testing.T) {
	a := Leggi(dir, true, "")
	if len(a.Errori) > 0 {
		t.Fatalf("errori: %v", a.Errori)
	}
	if a.PIVA != "IT01234567890" {
		t.Errorf("P.IVA trovata %q", a.PIVA)
	}
	if a.Altri != 1 {
		t.Errorf("altri file %d, voglio 1 (la ricevuta SdI)", a.Altri)
	}
	if a.Doppi != 1 {
		t.Errorf("doppi %d, voglio 1 (00003 in .xml e .xml.p7m)", a.Doppi)
	}
	var ricevute, p7m int
	for _, d := range a.Docs {
		if d.Dir == Ricevuta {
			ricevute++
		}
		if d.Num == "FT2026/000456" {
			p7m++
			if d.Imponibile != 3869 || d.Imposta != 631 {
				t.Errorf("p7m: imponibile %d imposta %d", d.Imponibile, d.Imposta)
			}
		}
		if d.Num == "99/2026" && d.Cess.Nome != "Delta Caffè di Né Più" {
			t.Errorf("Latin-1 letto male: %q", d.Cess.Nome)
		}
	}
	if ricevute != 2 || p7m != 1 {
		t.Errorf("ricevute %d (voglio 2), p7m %d", ricevute, p7m)
	}
	if a.Azienda.Nome != "Mario Rossi" {
		t.Errorf("azienda %q", a.Azienda.Nome)
	}
}

func TestFatturato(t *testing.T) {
	a := Leggi(dir, true, "01234567890")
	f := a.Fatturato(2026, time.Date(2026, 12, 31, 0, 0, 0, 0, time.Local))
	var sum int64
	for _, m := range f.Mesi {
		sum += m.Imponibile
	}
	if sum != f.Totali.Imponibile || sum == 0 {
		t.Errorf("mesi %d, totale %d", sum, f.Totali.Imponibile)
	}
	if f.Totali.NoteCredito != 1 {
		t.Errorf("note di credito %d", f.Totali.NoteCredito)
	}
	if !f.Forfettario {
		t.Error("non vede il forfettario")
	}
	if f.Ricevute.Fatture != 2 {
		t.Errorf("ricevute %d", f.Ricevute.Fatture)
	}
	// fino a marzo: meno
	g := a.Fatturato(2026, time.Date(2026, 3, 31, 0, 0, 0, 0, time.Local))
	if g.Totali.Imponibile >= f.Totali.Imponibile {
		t.Errorf("fino a marzo %d ≥ tutto l'anno %d", g.Totali.Imponibile, f.Totali.Imponibile)
	}
	t.Logf("2026: %s (prec. %s), 12 mesi %s, clienti %d", fattura.Euro(f.Totali.Imponibile), fattura.Euro(f.Precedente.Imponibile),
		fattura.Euro(f.UltimiDodici.Imponibile), len(f.Clienti))
}

func TestCents(t *testing.T) {
	for in, want := range map[string]int64{"1234.5": 123450, "-12.00": -1200, "0.125": 13, "0.12345678": 12, "": 0, "7": 700, "2.004": 200} {
		if got := fattura.Cents(in); got != want {
			t.Errorf("Cents(%q) = %d, voglio %d", in, got, want)
		}
	}
	if s := fattura.Euro(123456789); s != "1.234.567,89" {
		t.Errorf("Euro: %s", s)
	}
	if s := fattura.Number("24.00000000", 2, 8); s != "24,00" {
		t.Errorf("Number: %s", s)
	}
}

func TestSpeseScadenze(t *testing.T) {
	a := Leggi("../../testdata/archivio", true, "")
	var ric []*Doc
	for _, d := range a.Docs {
		if d.Dir == Ricevuta {
			ric = append(ric, d)
		}
	}
	if len(ric) == 0 {
		t.Fatal("nessuna ricevuta nei dati di prova")
	}
	y := ric[0].Data.Year()
	s := a.Spese(y, time.Date(y, 12, 31, 0, 0, 0, 0, time.Local))
	if s.Totali.Fatture == 0 || len(s.Fornitori) == 0 || s.Totali.Totale <= 0 {
		t.Fatalf("spese %+v", s.Totali)
	}
	sc := a.Scadenze(nil)
	if len(sc) == 0 {
		t.Fatal("nessuna scadenza")
	}
	for i := 1; i < len(sc); i++ {
		if !sc[i].Data.IsZero() && !sc[i-1].Data.IsZero() && sc[i].Data.Before(sc[i-1].Data) {
			t.Fatal("scadenze non in ordine")
		}
	}
	// segnate pagate, spariscono
	if left := a.Scadenze(func(*Doc) bool { return true }); len(left) != 0 {
		t.Fatalf("restano %d", len(left))
	}
	if ric[0].Chiave() == "" || ric[0].Chiave() == ric[len(ric)-1].Chiave() && len(ric) > 1 {
		t.Error("chiave")
	}
}
