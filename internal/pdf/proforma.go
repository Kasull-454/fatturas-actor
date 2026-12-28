package pdf

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-pdf/fpdf"
	"github.com/go-pdf/fpdf/contrib/gofpdi"

	"github.com/Kasull-454/fatturas-actor/internal/fattura"
	"github.com/Kasull-454/fatturas-actor/internal/proforma"
	"github.com/Kasull-454/fatturas-actor/internal/settings"
)

// Carta è una carta intestata pronta da usare: il file (PDF o immagine) e i
// margini. Path vuoto è un foglio bianco.
type Carta struct {
	Path                string
	Alto, Basso, Sx, Dx float64
	MostraAzienda       bool
}

// CartaDa fa la Carta di una carta intestata delle impostazioni, con i file
// in dir; nil è un foglio bianco con i dati dell'azienda.
func CartaDa(c *settings.CartaIntestata, dir string) Carta {
	if c == nil {
		return Carta{Alto: 15, Basso: 15, Sx: 15, Dx: 15, MostraAzienda: true}
	}
	k := Carta{Alto: c.MargineAlto, Basso: c.MargineBasso, Sx: c.MargineSx, Dx: c.MargineDx, MostraAzienda: c.MostraAzienda}
	if c.File != "" {
		k.Path = filepath.Join(dir, c.File)
	}
	if k.Sx <= 0 {
		k.Sx = 15
	}
	if k.Dx <= 0 {
		k.Dx = 15
	}
	if k.Alto <= 0 {
		k.Alto = 15
	}
	if k.Basso <= 0 {
		k.Basso = 15
	}
	return k
}

// sfondo disegna la carta intestata su ogni pagina.
func sfondo(r *renderer, path string) error {
	if path == "" {
		return nil
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("carta intestata: %w", err)
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".pdf":
		imp := gofpdi.NewImporter()
		var tpl int
		var perr error
		func() {
			defer func() {
				if e := recover(); e != nil {
					perr = fmt.Errorf("carta intestata: PDF non leggibile (%v)", e)
				}
			}()
			tpl = imp.ImportPage(r.f, path, 1, "/MediaBox")
		}()
		if perr != nil {
			return perr
		}
		r.onPage = func() { imp.UseImportedTemplate(r.f, tpl, 0, 0, r.pageW, r.pageH) }
	case ".png", ".jpg", ".jpeg":
		typ := strings.TrimPrefix(ext, ".")
		if typ == "jpeg" {
			typ = "jpg"
		}
		opt := fpdf.ImageOptions{ImageType: strings.ToUpper(typ), ReadDpi: false}
		r.f.RegisterImageOptions(path, opt)
		if err := r.f.Error(); err != nil {
			return fmt.Errorf("carta intestata: immagine non leggibile: %w", err)
		}
		r.onPage = func() { r.f.ImageOptions(path, 0, 0, r.pageW, r.pageH, false, opt, 0, "") }
	default:
		return fmt.Errorf("carta intestata: formato %s non supportato (PDF, PNG o JPG)", ext)
	}
	return nil
}

func euro(v float64) string { return fattura.FormatFloat(v, 2, 2) }

// Proforma fa il PDF di un proforma sulla carta intestata.
func Proforma(p *proforma.Proforma, az settings.Azienda, carta Carta) ([]byte, error) {
	r := newRenderer(carta.Sx, carta.Alto, carta.Dx, carta.Basso)
	if err := sfondo(r, carta.Path); err != nil {
		return nil, err
	}
	r.f.SetTitle("Fattura proforma "+p.Numero, true)
	r.f.SetFooterFunc(func() {
		r.f.SetY(r.pageH - r.bottom + 2)
		r.font("I", 6.5)
		r.color(testoTenue)
		r.f.CellFormat(r.width()*0.8, 4, "Documento privo di valore fiscale: la fattura sarà emessa al pagamento (art. 21 DPR 633/72).", "", 0, "L", false, 0, "")
		r.f.CellFormat(r.width()*0.2, 4, fmt.Sprintf("Pag. %d di {nb}", r.f.PageNo()), "", 0, "R", false, 0, "")
	})
	r.f.AliasNbPages("{nb}")
	r.addPage()
	w := r.width()
	top := r.f.GetY()

	// L'azienda a sinistra (se la carta non la ha già), il titolo a destra.
	leftEnd := top
	if carta.MostraAzienda {
		r.font("B", 11)
		r.color(testo)
		r.f.SetXY(r.left, top)
		r.f.MultiCell(w*0.55, 5, az.Denominazione, "", "L", false)
		r.font("", 8)
		r.color(testoTenue)
		var ls []string
		if az.Indirizzo != "" {
			ls = append(ls, az.Indirizzo)
		}
		if c := strings.TrimSpace(az.CAP + " " + az.Comune + prov(az.Provincia)); c != "" {
			ls = append(ls, c)
		}
		if az.PIVA != "" {
			ls = append(ls, "P.IVA "+az.PIVA)
		}
		if az.CF != "" && az.CF != az.PIVA {
			ls = append(ls, "C.F. "+az.CF)
		}
		for _, s := range []string{az.Email, az.PEC, az.Telefono} {
			if s != "" {
				ls = append(ls, s)
			}
		}
		for _, l := range ls {
			r.f.SetX(r.left)
			r.f.CellFormat(w*0.55, 3.8, l, "", 1, "L", false, 0, "")
		}
		leftEnd = r.f.GetY()
	}
	r.font("B", 15)
	r.color(testo)
	r.f.SetXY(r.left+w*0.5, top)
	r.f.CellFormat(w*0.5, 7, "FATTURA PROFORMA", "", 1, "R", false, 0, "")
	r.font("", 9)
	r.f.SetX(r.left + w*0.5)
	r.f.CellFormat(w*0.5, 5, "N. "+p.Numero+" del "+fattura.FormatDate(p.Data), "", 1, "R", false, 0, "")
	y := max(leftEnd, r.f.GetY()) + 5

	// Il cliente, a destra come nelle lettere.
	cl := p.Cliente
	var cls []string
	if cl.Indirizzo != "" {
		cls = append(cls, cl.Indirizzo)
	}
	if c := strings.TrimSpace(cl.CAP + " " + cl.Comune + prov(cl.Provincia)); c != "" {
		cls = append(cls, c)
	}
	if cl.Nazione != "" && cl.Nazione != "IT" {
		cls = append(cls, cl.Nazione)
	}
	if cl.PIVA != "" {
		cls = append(cls, "P.IVA "+cl.PIVA)
	}
	if cl.CF != "" && cl.CF != cl.PIVA {
		cls = append(cls, "C.F. "+cl.CF)
	}
	if cl.SDI != "" {
		cls = append(cls, "Codice destinatario "+cl.SDI)
	}
	if cl.PEC != "" {
		cls = append(cls, "PEC "+cl.PEC)
	}
	bx, bw := r.left+w*0.5, w*0.5
	r.f.SetXY(bx, y)
	r.font("", 7.5)
	r.color(testoTenue)
	r.f.CellFormat(bw, 4, "Spett.le", "", 1, "L", false, 0, "")
	r.f.SetX(bx)
	r.font("B", 10)
	r.color(testo)
	r.f.MultiCell(bw, 4.6, cl.Denominazione, "", "L", false)
	r.font("", 8.5)
	for _, l := range cls {
		r.f.SetX(bx)
		r.f.CellFormat(bw, 4, l, "", 1, "L", false, 0, "")
	}
	r.f.SetXY(r.left, r.f.GetY()+6)

	if p.Causale != "" {
		r.font("B", 8.5)
		r.color(testo)
		r.f.MultiCell(w, 4.2, "Oggetto: "+p.Causale, "", "L", false)
		r.f.SetY(r.f.GetY() + 3)
	}

	// Righe
	var rows [][]string
	for _, rg := range p.Righe {
		if strings.TrimSpace(rg.Descrizione) == "" && rg.Prezzo == 0 {
			continue
		}
		iva := fattura.FormatFloat(rg.IVA, 0, 2) + "%"
		if rg.IVA == 0 {
			iva = rg.Natura
			if iva == "" {
				iva = "0%"
			}
		}
		q := rg.Quantita
		if q == 0 {
			q = 1
		}
		rows = append(rows, []string{rg.Descrizione, fattura.FormatFloat(q, 0, 3), rg.UM, euro(rg.Prezzo), iva, euro(rg.Totale())})
	}
	r.table([]col{{"Descrizione", 0, ""}, {"Quantità", 18, "R"}, {"UM", 12, "C"}, {"Prezzo unitario", 26, "R"}, {"IVA", 14, "C"}, {"Importo", 26, "R"}}, rows)

	// Totali, a destra
	c := p.Calcola()
	type tl struct {
		label, value string
		bold         bool
	}
	var tot []tl
	tot = append(tot, tl{"Totale prestazioni", euro(c.Righe), false})
	if c.Rivalsa != 0 {
		tot = append(tot, tl{"Rivalsa INPS " + fattura.FormatFloat(p.Rivalsa, 0, 2) + "%", euro(c.Rivalsa), false})
		tot = append(tot, tl{"Imponibile", euro(c.Imponibile), false})
	}
	for _, a := range c.Riepilogo {
		if a.IVA != 0 {
			tot = append(tot, tl{"IVA " + fattura.FormatFloat(a.IVA, 0, 2) + "% su " + euro(a.Imponibile), euro(a.Imposta), false})
		}
	}
	if c.Bollo != 0 {
		tot = append(tot, tl{"Imposta di bollo", euro(c.Bollo), false})
	}
	tot = append(tot, tl{"Totale documento", "€ " + euro(c.Totale), true})
	if c.Ritenuta != 0 {
		tot = append(tot, tl{"Ritenuta d'acconto " + fattura.FormatFloat(p.Ritenuta, 0, 2) + "%", "-" + euro(c.Ritenuta), false})
		tot = append(tot, tl{"Netto a pagare", "€ " + euro(c.Netto), true})
	}
	r.need(float64(len(tot))*5.2 + 4)
	tx, tw := r.left+w*0.45, w*0.55
	for i, t := range tot {
		yy := r.f.GetY()
		if t.bold {
			r.f.SetFillColor(grigioEtichetta[0], grigioEtichetta[1], grigioEtichetta[2])
			r.f.Rect(tx, yy, tw, 5.6, "F")
			r.font("B", 9)
		} else {
			r.font("", 8.5)
		}
		r.color(testo)
		r.f.SetXY(tx+pad, yy)
		r.f.CellFormat(tw*0.65-pad, 5.6, t.label, "", 0, "L", false, 0, "")
		r.f.CellFormat(tw*0.35-pad, 5.6, t.value, "", 1, "R", false, 0, "")
		if i < len(tot)-1 && !t.bold {
			r.f.SetDrawColor(220, 220, 220)
			r.f.Line(tx, yy+5.6, tx+tw, yy+5.6)
		}
		r.f.SetY(yy + 5.6)
	}
	r.f.SetY(r.f.GetY() + 5)

	// Le nature e i riferimenti normativi delle righe senza IVA.
	var notes []string
	for _, a := range c.Riepilogo {
		if a.IVA == 0 && a.Natura != "" {
			if d, ok := fattura.Nature[a.Natura]; ok {
				notes = append(notes, "Natura "+a.Natura+": operazioni "+d+".")
			}
		}
	}
	if az.RegimeFiscale == "RF19" {
		notes = append(notes, "Operazione effettuata ai sensi dell'art. 1, commi da 54 a 89, della Legge n. 190/2014 (regime forfettario): non soggetta a IVA né a ritenuta d'acconto.")
	}
	if c.Bollo != 0 {
		notes = append(notes, "Imposta di bollo assolta in modo virtuale sull'originale.")
	}
	if len(notes) > 0 {
		r.font("", 7.5)
		r.color(testoTenue)
		for _, n := range notes {
			r.need(4)
			r.f.MultiCell(w, 3.6, n, "", "L", false)
		}
		r.f.SetY(r.f.GetY() + 3)
	}

	// Pagamento
	var pay [][2]string
	if p.Pagamento != "" {
		pay = append(pay, [2]string{"Modalità", fattura.ModalitaPagamento[p.Pagamento]})
	}
	if p.IBAN != "" {
		pay = append(pay, [2]string{"IBAN", p.IBAN})
	}
	if p.Banca != "" {
		pay = append(pay, [2]string{"Banca", p.Banca})
	}
	if p.Scadenza != "" {
		pay = append(pay, [2]string{"Scadenza", fattura.FormatDate(p.Scadenza)})
	}
	if len(pay) > 0 {
		r.boxes([]string{"Pagamento"}, [][][2]string{pay}, 0)
	}
	if strings.TrimSpace(p.Note) != "" {
		r.boxes([]string{"Note"}, [][][2]string{{{"", p.Note}}}, 0)
	}

	if err := r.f.Error(); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := r.f.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func prov(p string) string {
	if p == "" {
		return ""
	}
	return " (" + p + ")"
}
