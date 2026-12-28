// Package pdf fa i PDF delle fatture, con l'impaginazione del foglio di
// stile AssoSoftware (riquadri grigi con le etichette, tabelle a righe
// sottili), e dei proforma sulla carta intestata.
package pdf

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"
)

// Liberation Sans (SIL OFL 1.1, vedi fonts/LICENSE-LiberationSans): ha le
// stesse misure di Arial, il carattere del foglio di stile AssoSoftware, e
// tutti i caratteri che si trovano nelle fatture.
var (
	//go:embed fonts/LiberationSans-Regular.ttf
	fontRegular []byte
	//go:embed fonts/LiberationSans-Bold.ttf
	fontBold []byte
	//go:embed fonts/LiberationSans-Italic.ttf
	fontItalic []byte
)

const family = "Sans"

// I colori dell'impaginazione AssoSoftware.
var (
	grigioEtichetta = [3]int{230, 230, 230}
	grigioBordo     = [3]int{150, 150, 150}
	testo           = [3]int{20, 20, 20}
	testoTenue      = [3]int{90, 90, 90}
)

// col è una colonna di una tabella: titolo, larghezza in mm (0: il resto),
// allineamento ("L", "C", "R").
type col struct {
	title string
	w     float64
	align string
}

// renderer scrive un documento A4 con margini m (mm).
type renderer struct {
	f                        *fpdf.Fpdf
	left, top, right, bottom float64
	pageW, pageH             float64
	// onPage disegna quello che sta su ogni pagina prima del contenuto (la
	// carta intestata).
	onPage func()
}

func newRenderer(left, top, right, bottom float64) *renderer {
	f := fpdf.New("P", "mm", "A4", "")
	f.AddUTF8FontFromBytes(family, "", fontRegular)
	f.AddUTF8FontFromBytes(family, "B", fontBold)
	f.AddUTF8FontFromBytes(family, "I", fontItalic)
	f.SetMargins(left, top, right)
	f.SetAutoPageBreak(false, bottom)
	f.SetLineWidth(0.2)
	f.SetCreator("Fattura's Actor", true)
	r := &renderer{f: f, left: left, top: top, right: right, bottom: bottom}
	r.pageW, r.pageH = f.GetPageSize()
	return r
}

func (r *renderer) width() float64 { return r.pageW - r.left - r.right }

func (r *renderer) addPage() {
	r.f.AddPage()
	if r.onPage != nil {
		r.onPage()
	}
	r.f.SetXY(r.left, r.top)
}

// need va a una pagina nuova se non c'è posto per h mm; dice se l'ha fatto.
func (r *renderer) need(h float64) bool {
	if r.f.GetY()+h > r.pageH-r.bottom {
		r.addPage()
		return true
	}
	return false
}

func (r *renderer) font(style string, size float64) {
	r.f.SetFont(family, style, size)
}

func (r *renderer) color(c [3]int) { r.f.SetTextColor(c[0], c[1], c[2]) }

// lines spezza s nelle righe che stanno in w mm, con il carattere attuale;
// gli a capo restano.
func (r *renderer) lines(s string, w float64) []string {
	var out []string
	for _, para := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if para == "" {
			out = append(out, "")
			continue
		}
		out = append(out, r.f.SplitText(para, w)...)
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

// widths dà le larghezze delle colonne: quelle a 0 si dividono il resto.
func (r *renderer) widths(cols []col, total float64) []float64 {
	ws := make([]float64, len(cols))
	fixed, free := 0.0, 0
	for i, c := range cols {
		ws[i] = c.w
		fixed += c.w
		if c.w == 0 {
			free++
		}
	}
	if free > 0 {
		for i := range ws {
			if ws[i] == 0 {
				ws[i] = (total - fixed) / float64(free)
			}
		}
	}
	return ws
}

const (
	pad      = 1.2 // mm dentro le celle
	labelH   = 4.2 // l'altezza dell'intestazione di una colonna
	labelPt  = 6.8
	valuePt  = 7.8
	lineH    = 3.5 // l'interlinea dei valori
	sectionG = 3.0 // lo spazio fra i blocchi
)

// header disegna la riga delle etichette grigie di una tabella.
func (r *renderer) header(cols []col, ws []float64) {
	x, y := r.left, r.f.GetY()
	r.font("B", labelPt)
	r.color(testo)
	for i, c := range cols {
		r.f.SetFillColor(grigioEtichetta[0], grigioEtichetta[1], grigioEtichetta[2])
		r.f.SetDrawColor(grigioBordo[0], grigioBordo[1], grigioBordo[2])
		r.f.Rect(x, y, ws[i], labelH, "FD")
		r.f.SetXY(x+pad, y)
		r.f.CellFormat(ws[i]-2*pad, labelH, r.fit(c.title, ws[i]-2*pad), "", 0, alignOf(c.align), false, 0, "")
		x += ws[i]
	}
	r.f.SetXY(r.left, y+labelH)
}

// fit accorcia un'etichetta che non sta nella cella.
func (r *renderer) fit(s string, w float64) string {
	if r.f.GetStringWidth(s) <= w {
		return s
	}
	rs := []rune(s)
	for len(rs) > 1 && r.f.GetStringWidth(string(rs)+"…") > w {
		rs = rs[:len(rs)-1]
	}
	return string(rs) + "…"
}

func alignOf(a string) string {
	if a == "" {
		return "L"
	}
	return a
}

// table disegna una tabella: le etichette, poi le righe, che vanno a capo
// dentro le celle; a fine pagina riprende con le etichette.
func (r *renderer) table(cols []col, rows [][]string) {
	ws := r.widths(cols, r.width())
	r.need(labelH + lineH + 2*pad)
	r.header(cols, ws)
	r.font("", valuePt)
	for _, row := range rows {
		cells := make([][]string, len(cols))
		n := 1
		for i := range cols {
			v := ""
			if i < len(row) {
				v = row[i]
			}
			cells[i] = r.lines(v, ws[i]-2*pad)
			n = max(n, len(cells[i]))
		}
		h := float64(n)*lineH + pad
		// una riga troppo lunga per la pagina si spezza: qui va a pagina
		// nuova, e se non basta prosegue oltre il margine (raro: centinaia
		// di righe di descrizione).
		if r.need(h) {
			r.header(cols, ws)
			r.font("", valuePt)
		}
		x, y := r.left, r.f.GetY()
		r.f.SetDrawColor(grigioBordo[0], grigioBordo[1], grigioBordo[2])
		r.color(testo)
		for i := range cols {
			r.f.Rect(x, y, ws[i], h, "D")
			for j, ln := range cells[i] {
				r.f.SetXY(x+pad, y+pad/2+float64(j)*lineH)
				r.f.CellFormat(ws[i]-2*pad, lineH, ln, "", 0, alignOf(cols[i].align), false, 0, "")
			}
			x += ws[i]
		}
		r.f.SetXY(r.left, y+h)
	}
	r.f.SetY(r.f.GetY() + sectionG)
}

// boxes disegna dei riquadri affiancati, alti uguali: un'etichetta grigia e
// sotto le righe "Etichetta: valore" (l'etichetta in grassetto).
func (r *renderer) boxes(titles []string, contents [][][2]string, gap float64) {
	n := len(titles)
	w := (r.width() - gap*float64(n-1)) / float64(n)
	type ln struct {
		label bool
		text  string
	}
	all := make([][]ln, n)
	r.font("", valuePt)
	for i, kv := range contents {
		for _, p := range kv {
			if p[1] == "" {
				continue
			}
			text := p[1]
			if p[0] != "" {
				text = p[0] + ": " + p[1]
			}
			for k, l := range r.lines(text, w-2*pad) {
				all[i] = append(all[i], ln{label: k == 0 && p[0] != "", text: l})
			}
		}
	}
	maxN := 1
	for _, a := range all {
		maxN = max(maxN, len(a))
	}
	h := float64(maxN)*lineH + 2*pad
	r.need(labelH + h)
	y := r.f.GetY()
	for i := range titles {
		x := r.left + float64(i)*(w+gap)
		r.f.SetFillColor(grigioEtichetta[0], grigioEtichetta[1], grigioEtichetta[2])
		r.f.SetDrawColor(grigioBordo[0], grigioBordo[1], grigioBordo[2])
		r.f.Rect(x, y, w, labelH, "FD")
		r.f.Rect(x, y+labelH, w, h, "D")
		r.font("B", labelPt)
		r.color(testo)
		r.f.SetXY(x+pad, y)
		r.f.CellFormat(w-2*pad, labelH, titles[i], "", 0, "L", false, 0, "")
		for j, l := range all[i] {
			r.f.SetXY(x+pad, y+labelH+pad+float64(j)*lineH)
			if l.label {
				// "Etichetta:" in grassetto, il valore normale
				lab, val, _ := strings.Cut(l.text, ": ")
				r.font("B", valuePt)
				lw := r.f.GetStringWidth(lab + ": ")
				r.f.CellFormat(lw, lineH, lab+": ", "", 0, "L", false, 0, "")
				r.font("", valuePt)
				r.f.CellFormat(w-2*pad-lw, lineH, val, "", 0, "L", false, 0, "")
			} else {
				r.font("", valuePt)
				r.f.CellFormat(w-2*pad, lineH, l.text, "", 0, "L", false, 0, "")
			}
		}
	}
	r.f.SetXY(r.left, y+labelH+h+sectionG)
}

// title scrive il titolo di una sezione, maiuscolo come nel foglio di stile.
func (r *renderer) title(s string) {
	r.need(6 + labelH + lineH)
	r.font("B", 8)
	r.color(testo)
	r.f.CellFormat(r.width(), 5, strings.ToUpper(s), "", 1, "L", false, 0, "")
}

// pageNumbers scrive "Pag. x di y" in fondo a ogni pagina.
func (r *renderer) pageNumbers(prefix string) {
	r.f.AliasNbPages("{nb}")
	r.f.SetFooterFunc(func() {
		r.f.SetY(r.pageH - r.bottom + 3)
		r.font("", 6.5)
		r.color(testoTenue)
		r.f.CellFormat(r.width()/2, 4, prefix, "", 0, "L", false, 0, "")
		r.f.CellFormat(r.width()/2, 4, "Pag. "+strconv.Itoa(r.f.PageNo())+" di {nb}", "", 0, "R", false, 0, "")
	})
}
