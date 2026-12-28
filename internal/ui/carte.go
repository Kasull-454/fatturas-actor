package ui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/icone"
	"github.com/Kasull-454/fatturas-actor/internal/pdf"
	"github.com/Kasull-454/fatturas-actor/internal/proforma"
	"github.com/Kasull-454/fatturas-actor/internal/settings"
)

// carteState è la pagina delle carte intestate.
type carteState struct {
	changed bool
}

func (u *UI) cartePage() *kirigo.Page {
	return &kirigo.Page{Title: "Carta intestata", Key: "carte",
		Actions: []kirigo.Action{{Text: "Aggiungi una carta intestata", Icon: icone.Aggiungi, Do: u.chooseCarta}},
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			p := pc.Palette
			ui.Text(c, "La carta intestata è lo sfondo dei proforma: un PDF (la prima pagina) o un'immagine PNG o JPG a pagina intera, A4. "+
				"I margini dicono dove sta il testo, per non scrivere sopra il logo e il piè di pagina.").TextColor(p.MutedText)
			u.statusLine(c, pc)
			if len(u.S.CarteIntestate) == 0 {
				kirigo.PlaceholderMessage(c, pc, icone.Carta, "Nessuna carta intestata",
					"Senza, i proforma si stampano su un foglio bianco con i dati dell'azienda in alto.")
				ui.Row(c).Justify(ui.Center).Children(func() {
					if ui.PrimaryButton(c, "Aggiungi una carta intestata…").Clicked() {
						u.chooseCarta()
					}
				})
				return
			}
			remove := -1
			for i := range u.S.CarteIntestate {
				k := &u.S.CarteIntestate[i]
				kirigo.Card(c.Key(k.ID), pc, func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						if ui.TextInput(c, &k.Nome).Label("Nome della carta intestata").Grow(1).Changed() {
							u.carte.changed = true
						}
						def := u.S.CartaPredefinita == k.ID
						if ui.Checkbox(c, &def, "Predefinita").Changed() {
							if def {
								u.S.CartaPredefinita = k.ID
							} else {
								u.S.CartaPredefinita = ""
							}
							u.save()
						}
					})
					path := filepath.Join(u.Store.CarteDir(), k.File)
					file := k.File
					if !exists(path) {
						file += " (manca il file!)"
					}
					ui.Text(c, file).FontSize(12).TextColor(p.MutedText)
					kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
						num := func(label string, v *float64) {
							f.Row(label, func() {
								if ui.NumberInput(c, v, 0, 150, 1).Label(label).Width(150).Changed() {
									u.carte.changed = true
								}
								ui.Text(c, "mm").TextColor(p.MutedText)
							})
						}
						num("Margine alto", &k.MargineAlto)
						num("Margine basso", &k.MargineBasso)
						num("Margine sinistro", &k.MargineSx)
						num("Margine destro", &k.MargineDx)
						f.Row("Dati dell'azienda", func() {
							if ui.Checkbox(c, &k.MostraAzienda, "Scrivili in alto (la carta non li ha)").Changed() {
								u.carte.changed = true
							}
						})
					})
					ui.Row(c).Gap(8).Children(func() {
						if ui.Button(c, "Anteprima").Clicked() {
							u.previewCarta(k)
						}
						ui.Spacer(c)
						if ui.Button(c, "Elimina").Clicked() {
							remove = i
						}
					})
				})
			}
			if remove >= 0 {
				k := u.S.CarteIntestate[remove]
				u.ask("Eliminare la carta intestata «"+k.Nome+"»?", func() {
					for i := range u.S.CarteIntestate {
						if u.S.CarteIntestate[i].ID == k.ID {
							u.S.CarteIntestate = append(u.S.CarteIntestate[:i], u.S.CarteIntestate[i+1:]...)
							break
						}
					}
					if u.S.CartaPredefinita == k.ID {
						u.S.CartaPredefinita = ""
					}
					os.Remove(filepath.Join(u.Store.CarteDir(), k.File))
					u.save()
				})
			}
			if u.carte.changed {
				ui.Row(c).Justify(ui.End).Children(func() {
					if ui.PrimaryButton(c, "Salva le modifiche").Clicked() {
						u.save()
						u.carte.changed = false
						u.setStatus("Carte intestate salvate.", false)
					}
				})
			}
		}}
}

// chooseCarta sceglie un file e lo aggiunge come carta intestata.
func (u *UI) chooseCarta() {
	w := u.App.Window
	if w == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: w, Title: "Scegli la carta intestata",
			Filters: []mygo.FileFilter{{Name: "PDF o immagini", Extensions: []string{"pdf", "png", "jpg", "jpeg"}}}})
		if err != nil || len(paths) == 0 {
			return
		}
		w.Update(func() {
			if err := u.AddCarta(paths[0]); err != nil {
				u.setStatus("Carta intestata non aggiunta: "+err.Error(), true)
			}
		})
	}()
}

// AddCarta copia un file fra le carte intestate e la aggiunge, con i
// margini di partenza.
func (u *UI) AddCarta(src string) error {
	ext := strings.ToLower(filepath.Ext(src))
	switch ext {
	case ".pdf", ".png", ".jpg", ".jpeg":
	default:
		return fmt.Errorf("formato %s non supportato: PDF, PNG o JPG", ext)
	}
	id := fmt.Sprintf("carta-%d", time.Now().UnixNano())
	if err := os.MkdirAll(u.Store.CarteDir(), 0o755); err != nil {
		return err
	}
	dst := filepath.Join(u.Store.CarteDir(), id+ext)
	if err := copyFile(src, dst); err != nil {
		return err
	}
	k := settings.CartaIntestata{ID: id, Nome: strings.TrimSuffix(filepath.Base(src), filepath.Ext(src)), File: id + ext,
		MargineAlto: 40, MargineBasso: 25, MargineSx: 15, MargineDx: 15}
	u.S.CarteIntestate = append(u.S.CarteIntestate, k)
	if u.S.CartaPredefinita == "" {
		u.S.CartaPredefinita = id
	}
	u.save()
	u.setStatus("Aggiunta «"+k.Nome+"»: controlla i margini con l'anteprima.", false)
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// previewCarta fa un proforma d'esempio sulla carta e lo apre.
func (u *UI) previewCarta(k *settings.CartaIntestata) {
	pf := &proforma.Proforma{Numero: "PF 0/" + itoa(u.Now().Year()), Data: u.Now().Format("2006-01-02"),
		Cliente: proforma.Cliente{Denominazione: "Cliente di esempio S.r.l.", PIVA: "IT00000000000", Indirizzo: "Via dell'Esempio 1", CAP: "00100", Comune: "Roma", Provincia: "RM"},
		Causale: "Anteprima della carta intestata", Pagamento: "MP05", IBAN: u.S.Azienda.IBAN,
		Righe: []proforma.Riga{{Descrizione: "Prima riga d'esempio, con una descrizione abbastanza lunga da andare a capo nella sua cella", Quantita: 2, UM: "ore", Prezzo: 50, IVA: u.ivaDefault(), Natura: u.naturaDefault()},
			{Descrizione: "Seconda riga", Quantita: 1, Prezzo: 120, IVA: u.ivaDefault(), Natura: u.naturaDefault()}}}
	data, err := pdf.Proforma(pf, u.S.Azienda, pdf.CartaDa(k, u.Store.CarteDir()))
	if err != nil {
		u.setStatus("Anteprima non riuscita: "+err.Error(), true)
		return
	}
	out := filepath.Join(os.TempDir(), "fatturas-anteprima-"+k.ID+".pdf")
	if err := os.WriteFile(out, data, 0o644); err != nil {
		u.setStatus("Anteprima non riuscita: "+err.Error(), true)
		return
	}
	u.openPath(out)
}
