package ui

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/archivio"
	"github.com/Kasull-454/fatturas-actor/internal/fattura"
	"github.com/Kasull-454/fatturas-actor/internal/icone"
	"github.com/Kasull-454/fatturas-actor/internal/pdf"
	"github.com/Kasull-454/fatturas-actor/internal/proforma"
)

// editState è il proforma in modifica.
type editState struct {
	p        *proforma.Proforma
	data     time.Time
	scadenza time.Time
	hasScad  bool
	cliente  string // la scelta fra i clienti noti
	carta    string // il nome della carta intestata scelta
	saved    bool
	err      string
	pdf      string
}

var aliquote = []string{"22%", "10%", "5%", "4%", "0%"}

// nature sono le nature per le righe senza IVA, le più usate prima.
var nature = []string{"N2.2", "N2.1", "N1", "N3.1", "N3.2", "N4", "N5", "N6.9", "N7"}

var pagamenti = []string{"MP05", "MP01", "MP02", "MP08", "MP12", "MP19", "MP23"}

func pagamentoLabel(code string) string { return code + " · " + fattura.ModalitaPagamento[code] }

func (u *UI) proformaPage() *kirigo.Page {
	return &kirigo.Page{Title: "Proforma", Key: "proforma",
		Actions: []kirigo.Action{{Text: "Nuovo proforma", Icon: icone.Aggiungi, Do: func() { u.newProforma(nil) }}},
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			p := pc.Palette
			u.statusLine(c, pc)
			if len(u.pfs) == 0 {
				kirigo.PlaceholderMessage(c, pc, icone.Proforma, "Nessun proforma",
					"Un proforma anticipa la fattura: lo si manda al cliente prima del pagamento, sulla carta intestata. Non ha valore fiscale.")
				ui.Row(c).Justify(ui.Center).Children(func() {
					if ui.PrimaryButton(c, "Nuovo proforma").Clicked() {
						u.newProforma(nil)
					}
				})
				return
			}
			fb := fatturabile(u.pfs, u.Archivio(), 0)
			for i, pf := range u.pfs {
				calc := pf.Calcola()
				stato, statoCol := statoProforma(fb.Fatturati[pf.ID], p)
				row := ui.ButtonBase(c.Key(pf.ID)).Padding(8, 10).Radius(pc.Style.ButtonRadius).Cursor(ui.CursorPointer).Label("Proforma " + pf.Numero)
				if i%2 == 1 {
					row.Background(p.Separator.Alpha(0.18))
				}
				if row.Hovered() || (u.edit.p != nil && u.edit.p.ID == pf.ID) {
					row.Background(p.Hover.Alpha(0.3))
				}
				row.Children(func() {
					ui.Row(c).Gap(10).AlignItems(ui.Center).FillWidth().Children(func() {
						ui.Text(c, pf.Numero).Width(100).Bold().TextColor(p.ViewText)
						ui.Text(c, fattura.FormatDate(pf.Data)).Width(82).TextColor(p.MutedText)
						ui.Text(c, pf.Cliente.Denominazione).Grow(1).Shrink(1).MinWidth(0).Ellipsis("…").TextColor(p.ViewText)
						ui.Text(c, stato).Width(90).FontSize(12).TextColor(statoCol)
						ui.Text(c, "€ "+fattura.FormatFloat(calc.Totale, 2, 2)).Width(110).TextAlign(ui.End).TextColor(p.ViewText)
					})
				})
				if row.Clicked() {
					u.editProforma(pf)
				}
			}
		}}
}

// newProforma apre un proforma nuovo: numero, data, carta, pagamento
// dalle impostazioni; il cliente e le righe dalla fattura d, se c'è.
func (u *UI) newProforma(d *archivio.Doc) {
	now := u.Now()
	year := strconv.Itoa(now.Year())
	if u.S.ProssimoProforma == nil {
		u.S.ProssimoProforma = map[string]int{}
	}
	n := u.S.ProssimoProforma[year]
	if n == 0 {
		n = 1
	}
	pf := &proforma.Proforma{Numero: proforma.Numero(n, now.Year()), Data: now.Format("2006-01-02"),
		Pagamento: "MP05", IBAN: u.S.Azienda.IBAN, Banca: u.S.Azienda.Banca, Carta: u.S.CartaPredefinita,
		Bollo: u.S.Azienda.RegimeFiscale == "RF19",
		Righe: []proforma.Riga{{Quantita: 1, IVA: u.ivaDefault(), Natura: u.naturaDefault()}}}
	if d != nil {
		pf.Cliente = clienteDa(d)
		var righe []proforma.Riga
		for _, l := range d.B().DatiBeniServizi.DettaglioLinee {
			righe = append(righe, proforma.Riga{Descrizione: l.Descrizione, Quantita: fattura.Float(l.Quantita), UM: l.UnitaMisura,
				Prezzo: fattura.Float(l.PrezzoUnitario), IVA: fattura.Float(l.AliquotaIVA), Natura: l.Natura})
		}
		if len(righe) > 0 {
			pf.Righe = righe
		}
		if g := d.B().DatiGenerali.DatiGeneraliDocumento; len(g.Causale) > 0 {
			pf.Causale = strings.Join(g.Causale, "")
		}
	}
	u.section = "proforma"
	u.App.Pages.ReplaceAll(u.proformaPage())
	u.editProforma(pf)
}

func (u *UI) ivaDefault() float64 {
	if u.S.Azienda.RegimeFiscale == "RF19" || u.S.Azienda.RegimeFiscale == "RF02" {
		return 0
	}
	return 22
}

func (u *UI) naturaDefault() string {
	if u.ivaDefault() == 0 {
		return "N2.2"
	}
	return ""
}

func clienteDa(d *archivio.Doc) proforma.Cliente {
	s := &d.F.Header.CessionarioCommittente
	sd := s.Sede
	return proforma.Cliente{Denominazione: s.Nome(), PIVA: s.PIVA(), CF: s.DatiAnagrafici.CodiceFiscale,
		Indirizzo: strings.TrimSpace(sd.Indirizzo + " " + sd.NumeroCivico), CAP: sd.CAP, Comune: sd.Comune, Provincia: sd.Provincia,
		Nazione: sd.Nazione, SDI: d.F.Header.DatiTrasmissione.CodiceDestinatario, PEC: d.F.Header.DatiTrasmissione.PECDestinatario}
}

// editProforma apre l'editor accanto all'elenco, su una copia.
func (u *UI) editProforma(pf *proforma.Proforma) {
	cp := *pf
	cp.Righe = append([]proforma.Riga(nil), pf.Righe...)
	e := editState{p: &cp, data: fattura.Date(cp.Data), carta: "Foglio bianco"}
	if e.data.IsZero() {
		e.data = u.Now()
	}
	if t := fattura.Date(cp.Scadenza); !t.IsZero() {
		e.scadenza, e.hasScad = t, true
	} else {
		e.scadenza = e.data.AddDate(0, 0, 30)
	}
	if k := u.S.Carta(cp.Carta); k != nil {
		e.carta = k.Nome
	}
	u.edit = e
	u.App.Pages.PopTo(0)
	u.App.Pages.Push(u.editorPage())
	u.invalidate()
}

func (u *UI) cartaNames() []string {
	names := []string{"Foglio bianco"}
	for _, k := range u.S.CarteIntestate {
		names = append(names, k.Nome)
	}
	return names
}

// collect riporta nel proforma quello che l'editor tiene a parte.
func (u *UI) collect() *proforma.Proforma {
	e := &u.edit
	pf := e.p
	pf.Data = e.data.Format("2006-01-02")
	pf.Scadenza = ""
	if e.hasScad {
		pf.Scadenza = e.scadenza.Format("2006-01-02")
	}
	pf.Carta = ""
	for _, k := range u.S.CarteIntestate {
		if k.Nome == e.carta {
			pf.Carta = k.ID
		}
	}
	return pf
}

// saveProforma salva il proforma in modifica, e se è nuovo fa avanzare la
// numerazione.
func (u *UI) saveProforma() error {
	pf := u.collect()
	if strings.TrimSpace(pf.Cliente.Denominazione) == "" {
		return errors.New("manca il cliente")
	}
	isNew := pf.ID == ""
	if err := u.PF.Save(pf); err != nil {
		return err
	}
	if isNew {
		year := pf.Data[:4]
		if u.S.ProssimoProforma == nil {
			u.S.ProssimoProforma = map[string]int{}
		}
		if n := numeroProforma(pf.Numero); n >= u.S.ProssimoProforma[year] {
			u.S.ProssimoProforma[year] = n + 1
		}
		u.save()
	}
	u.reloadProforma()
	return nil
}

// numeroProforma è il numero progressivo in "PF 3/2026".
func numeroProforma(s string) int {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "PF"))
	n, _, _ := strings.Cut(s, "/")
	v, _ := strconv.Atoi(strings.TrimSpace(n))
	return v
}

// proformaPDF fa il PDF del proforma in modifica, e lo apre.
func (u *UI) proformaPDF() (string, error) {
	pf := u.collect()
	carta := pdf.CartaDa(u.S.Carta(pf.Carta), u.Store.CarteDir())
	data, err := pdf.Proforma(pf, u.S.Azienda, carta)
	if err != nil {
		return "", err
	}
	dir := u.S.CartellaProformaPDF
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, "Documenti", "Proforma")
		if _, err := os.Stat(filepath.Join(home, "Documenti")); err != nil {
			dir = filepath.Join(home, "Documents", "Proforma")
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := strings.NewReplacer("/", "-", " ", "_", "\\", "-").Replace(pf.Numero)
	if cl := safeName(pf.Cliente.Denominazione); cl != "" {
		name += "_" + cl
	}
	out := filepath.Join(dir, name+".pdf")
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return "", err
	}
	pf.PDF = out
	return out, nil
}

func safeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-':
			b.WriteRune(r)
		case r == ' ' || r == '.' || r == '_':
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "_") {
				b.WriteByte('_')
			}
		}
		if b.Len() >= 40 {
			break
		}
	}
	return strings.Trim(b.String(), "_")
}

func (u *UI) editorPage() *kirigo.Page {
	return &kirigo.Page{Title: "Proforma " + u.edit.p.Numero, Key: "editor",
		Actions: []kirigo.Action{{Text: "Chiudi vista laterale", Icon: icone.Chiudi, Do: func() { u.edit = editState{}; u.App.Pages.PopTo(0); u.invalidate() }}},
		Content: u.editorContent}
}

func (u *UI) editorContent(c *ui.Context, pc *kirigo.PageContext) {
	e := &u.edit
	if e.p == nil {
		return
	}
	pf := e.p
	p := pc.Palette
	changed := false
	mark := func(el ui.Element) ui.Element {
		if el.Changed() {
			changed = true
		}
		return el
	}

	kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
		f.Section("Documento")
		f.Row("Numero", func() { mark(ui.TextInput(c, &pf.Numero).Label("Numero").Width(160)) })
		f.Row("Data", func() { mark(ui.DateInput(c, &e.data).Label("Data")) })
		f.Row("Carta intestata", func() {
			mark(ui.Select(c, &e.carta, u.cartaNames()).Label("Carta intestata").MinWidth(220))
		})
		f.Row("Oggetto", func() {
			mark(ui.TextInput(c, &pf.Causale).Placeholder("Es. Sviluppo software, dicembre 2026").Label("Oggetto").Grow(1))
		})

		f.Section("Cliente")
		if a := u.Archivio(); a != nil {
			if known := a.ClientiNoti(); len(known) > 0 {
				names := make([]string, len(known))
				for i, d := range known {
					names[i] = d.Cess.Nome
				}
				sort.Strings(names)
				f.Row("Dalle fatture", func() {
					if ui.Combobox(c, &e.cliente, names).Label("Cliente dalle fatture").Placeholder("Scegli un cliente noto…").MinWidth(260).Changed() {
						for _, d := range known {
							if d.Cess.Nome == e.cliente {
								pf.Cliente = clienteDa(d)
							}
						}
						changed = true
					}
				})
			}
		}
		cl := &pf.Cliente
		f.Row("Denominazione", func() { mark(ui.TextInput(c, &cl.Denominazione).Label("Denominazione").Grow(1)) })
		f.Row("P.IVA e C.F.", func() {
			ui.Row(c).Gap(6).Grow(1).Children(func() {
				mark(ui.TextInput(c, &cl.PIVA).Placeholder("Partita IVA").Label("Partita IVA del cliente").Grow(1))
				mark(ui.TextInput(c, &cl.CF).Placeholder("Codice fiscale").Label("Codice fiscale del cliente").Grow(1))
			})
		})
		f.Row("Indirizzo", func() { mark(ui.TextInput(c, &cl.Indirizzo).Label("Indirizzo del cliente").Grow(1)) })
		f.Row("CAP, comune, prov.", func() {
			ui.Row(c).Gap(6).Grow(1).Children(func() {
				mark(ui.TextInput(c, &cl.CAP).Placeholder("CAP").Label("CAP").Width(80))
				mark(ui.TextInput(c, &cl.Comune).Placeholder("Comune").Label("Comune").Grow(1))
				mark(ui.TextInput(c, &cl.Provincia).Placeholder("Prov.").Label("Provincia").Width(60))
			})
		})
		f.Row("SDI e PEC", func() {
			ui.Row(c).Gap(6).Grow(1).Children(func() {
				mark(ui.TextInput(c, &cl.SDI).Placeholder("Codice destinatario").Label("Codice destinatario").Width(170))
				mark(ui.TextInput(c, &cl.PEC).Placeholder("PEC").Label("PEC del cliente").Grow(1))
			})
		})
	})

	// Le righe
	kirigo.Card(c, pc, func() {
		kirigo.Heading(c, pc, "Righe", 3)
		remove := -1
		for i := range pf.Righe {
			r := &pf.Righe[i]
			ck := c.Key(fmt.Sprint("riga", i))
			ui.Column(ck).Gap(4).Padding(4, 0).Children(func() {
				mark(ui.TextArea(c, &r.Descrizione).Placeholder("Descrizione").Label(fmt.Sprintf("Descrizione della riga %d", i+1)).MinHeight(34).FillWidth())
				ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
					ui.Text(c, "Q.tà").FontSize(12).TextColor(p.MutedText)
					mark(ui.NumberInput(c, &r.Quantita, 0, 1e7, 1).Label("Quantità").Width(150))
					mark(ui.TextInput(c, &r.UM).Placeholder("UM").Label("Unità di misura").Width(60))
					ui.Text(c, "Prezzo €").FontSize(12).TextColor(p.MutedText)
					mark(ui.NumberInput(c, &r.Prezzo, -1e9, 1e9, 0.01).Label("Prezzo unitario").Width(180))
					iva := fattura.FormatFloat(r.IVA, 0, 2) + "%"
					if mark(ui.Select(c, &iva, aliquote).Label("Aliquota IVA").Width(90)).Changed() {
						v, _ := strconv.ParseFloat(strings.TrimSuffix(iva, "%"), 64)
						r.IVA = v
						if v == 0 && r.Natura == "" {
							r.Natura = "N2.2"
						}
					}
					if r.IVA == 0 {
						if r.Natura == "" {
							r.Natura = nature[0]
						}
						mark(ui.Select(c, &r.Natura, nature).Label("Natura").Width(100).Tooltip(fattura.Nature[r.Natura]))
					}
					ui.Spacer(c)
					ui.Text(c, "€ "+fattura.FormatFloat(r.Totale(), 2, 2)).Bold().TextColor(p.ViewText)
					if len(pf.Righe) > 1 {
						if ui.Button(c, "Togli").Label(fmt.Sprintf("Togli la riga %d", i+1)).Clicked() {
							remove = i
						}
					}
				})
			})
			if i < len(pf.Righe)-1 {
				ui.Divider(c.Key(fmt.Sprint("div", i)))
			}
		}
		if remove >= 0 {
			pf.Righe = append(pf.Righe[:remove], pf.Righe[remove+1:]...)
			changed = true
		}
		if ui.Button(c, "Aggiungi una riga").Clicked() {
			last := proforma.Riga{Quantita: 1, IVA: u.ivaDefault(), Natura: u.naturaDefault()}
			if n := len(pf.Righe); n > 0 {
				last.IVA, last.Natura, last.UM = pf.Righe[n-1].IVA, pf.Righe[n-1].Natura, pf.Righe[n-1].UM
			}
			pf.Righe = append(pf.Righe, last)
			changed = true
		}
	})

	calc := pf.Calcola()
	kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
		f.Section("Contributi e imposte")
		f.Row("Rivalsa INPS %", func() {
			mark(ui.NumberInput(c, &pf.Rivalsa, 0, 100, 1).Label("Rivalsa INPS percentuale").Width(150))
			ui.Text(c, "4% per la gestione separata").FontSize(12).TextColor(p.MutedText)
		})
		f.Row("Ritenuta d'acconto %", func() {
			mark(ui.NumberInput(c, &pf.Ritenuta, 0, 100, 1).Label("Ritenuta d'acconto percentuale").Width(150))
			ui.Text(c, "20% per i professionisti, se il cliente è sostituto d'imposta").FontSize(12).TextColor(p.MutedText)
		})
		f.Row("Bollo", func() {
			mark(ui.Checkbox(c, &pf.Bollo, "Imposta di bollo da 2 €"))
			if calc.BolloDovuto && !pf.Bollo {
				ui.Text(c, "dovuto: le righe senza IVA superano 77,47 €").FontSize(12).TextColor(p.Neutral)
			}
		})
		f.Section("Pagamento")
		f.Row("Modalità", func() {
			labels := make([]string, len(pagamenti))
			sel := ""
			for i, code := range pagamenti {
				labels[i] = pagamentoLabel(code)
				if code == pf.Pagamento {
					sel = labels[i]
				}
			}
			if mark(ui.Select(c, &sel, labels).Label("Modalità di pagamento").MinWidth(220)).Changed() {
				pf.Pagamento, _, _ = strings.Cut(sel, " ")
			}
		})
		f.Row("IBAN", func() { mark(ui.TextInput(c, &pf.IBAN).Label("IBAN").Grow(1)) })
		f.Row("Banca", func() { mark(ui.TextInput(c, &pf.Banca).Label("Banca").Grow(1)) })
		f.Row("Scadenza", func() {
			mark(ui.Checkbox(c, &e.hasScad, ""))
			if e.hasScad {
				mark(ui.DateInput(c, &e.scadenza).Label("Scadenza"))
			}
		})
		f.Row("Fatturato", func() {
			mark(ui.Checkbox(c, &pf.Fatturata, "Già fatturato (se la fattura non si trova da sola)"))
		})
		f.Section("Note")
		f.Row("Note", func() { mark(ui.TextArea(c, &pf.Note).Label("Note").MinHeight(50).Grow(1)) })
	})

	// I totali
	kirigo.Card(c, pc, func() {
		line := func(k string, v float64, bold bool) {
			ui.Row(c.Key(k)).Children(func() {
				ui.Text(c, k).Grow(1).TextColor(p.MutedText)
				t := ui.Text(c, "€ "+fattura.FormatFloat(v, 2, 2)).TextColor(p.ViewText)
				if bold {
					t.Bold().FontSize(15)
				}
			})
		}
		line("Totale prestazioni", calc.Righe, false)
		if calc.Rivalsa != 0 {
			line("Rivalsa INPS", calc.Rivalsa, false)
		}
		if calc.Imposta != 0 {
			line("IVA", calc.Imposta, false)
		}
		if calc.Bollo != 0 {
			line("Bollo", calc.Bollo, false)
		}
		line("Totale documento", calc.Totale, true)
		if calc.Ritenuta != 0 {
			line("Ritenuta d'acconto", -calc.Ritenuta, false)
			line("Netto a pagare", calc.Netto, true)
		}
	})
	if u.S.Azienda.Denominazione == "" {
		kirigo.InlineMessage(c, pc, kirigo.Warning, "Mancano i dati dell'azienda: si mettono in Impostazioni (anche presi dalle fatture emesse).")
	}

	if changed {
		e.saved, e.err = false, ""
	}
	ui.Row(c).Gap(8).Padding(8, 0, 0, 0).Wrap().AlignItems(ui.Center).Children(func() {
		if pf.ID != "" {
			if ui.Button(c, "Elimina").Clicked() {
				id, num := pf.ID, pf.Numero
				u.ask("Eliminare il proforma "+num+"?", func() {
					if err := u.PF.Delete(id); err != nil {
						u.setStatus("Non eliminato: "+err.Error(), true)
					}
					u.reloadProforma()
					u.edit = editState{}
					u.App.Pages.PopTo(0)
				})
			}
			if ui.Button(c, "Duplica").Clicked() {
				cp := *u.collect()
				cp.ID, cp.PDF = "", ""
				now := u.Now()
				n := u.S.ProssimoProforma[strconv.Itoa(now.Year())]
				cp.Numero, cp.Data = proforma.Numero(max(n, 1), now.Year()), now.Format("2006-01-02")
				u.editProforma(&cp)
				return
			}
		}
		ui.Spacer(c)
		switch {
		case e.err != "":
			ui.Text(c, e.err).TextColor(p.Negative)
		case e.pdf != "" && e.saved:
			ui.Text(c, "PDF: "+e.pdf).FontSize(12).TextColor(p.Positive).Ellipsis("…").Shrink(1)
		case e.saved:
			ui.Text(c, "Salvato").TextColor(p.Positive)
		}
		if ui.Button(c, "Salva").Clicked() {
			if err := u.saveProforma(); err != nil {
				e.err = "Non salvato: " + err.Error()
			} else {
				e.saved, e.pdf = true, ""
			}
		}
		if ui.PrimaryButton(c, "Salva e crea il PDF").Clicked() {
			out, err := u.proformaPDF()
			if err == nil {
				err = u.saveProforma()
			}
			if err != nil {
				e.err = err.Error()
			} else {
				e.saved, e.pdf = true, out
				u.openPath(out)
			}
		}
	})
}

// saveAttachment salva un allegato di una fattura accanto al suo XML.
func saveAttachment(xmlPath string, a fattura.Allegato) (string, error) {
	data, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(a.Attachment), ""))
	if err != nil {
		return "", err
	}
	name := filepath.Base(a.NomeAttachment)
	if name == "" || name == "." {
		name = "allegato"
	}
	if a.FormatoAttachment != "" && filepath.Ext(name) == "" {
		name += "." + strings.ToLower(a.FormatoAttachment)
	}
	out := filepath.Join(filepath.Dir(xmlPath), name)
	return out, os.WriteFile(out, data, 0o644)
}
