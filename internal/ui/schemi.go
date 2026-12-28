package ui

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/icone"
)

// schemaSistema è la voce dello schema del sistema.
const schemaSistema = "Come il sistema"

// nomiSchemi sono i nomi in italiano degli schemi pronti che ne hanno uno.
var nomiSchemi = map[string]string{"breeze": "Brezza", "breeze-dark": "Brezza scuro"}

// schema è una voce del selettore.
type schema struct {
	id, nome string
	sc       kde.Scheme
}

// schemi sono gli schemi pronti di libchiyuki e poi quelli KDE installati
// (letti una volta: i file non cambiano mentre l'app è aperta), per nome
// senza doppioni.
var schemi = sync.OnceValue(func() []schema {
	var out []schema
	seen := map[string]bool{}
	for _, n := range kde.Schemes() {
		nome := n.Name
		if it, ok := nomiSchemi[n.ID]; ok {
			nome = it
		}
		out = append(out, schema{n.ID, nome, n.Scheme})
		seen[n.ID] = true
	}
	// i nomi sono le voci del selettore: uno schema con il nome di uno già
	// messo (lo stesso in due file) non si ripete, vale il primo, il tuo
	nomi := map[string]bool{}
	for _, n := range kde.InstalledSchemes() {
		nome := n.Name + " (KDE)"
		if seen[n.ID] || nomi[nome] {
			continue
		}
		nomi[nome] = true
		out = append(out, schema{n.ID, nome, n.Scheme})
	}
	return out
})

func trovaSchema(id string) (schema, bool) {
	for _, s := range schemi() {
		if s.id == id {
			return s, true
		}
	}
	return schema{}, false
}

// setSchema sceglie lo schema id ("" quello del sistema) per l'app, in
// chiyukiappsrc.
func (u *UI) setSchema(id string) { u.writeAppPref(keySchema, id) }

// schemaCard è il selettore dello schema colori, con i suoi colori.
func (u *UI) schemaCard(c *ui.Context, pc *kirigo.PageContext) {
	p := pc.Palette
	kirigo.Card(c, pc, func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Wrap().Children(func() {
			if svg := kirigo.Icon(icone.Colori, 22); svg != nil {
				ui.Icon(c, svg).Size(22, 22).TextColor(p.Accent).Shrink(0)
			}
			ui.Column(c).Gap(2).Grow(1).Shrink(1).MinWidth(200).Children(func() {
				ui.Text(c, "Schema colori").Bold()
				ui.Text(c, schemaNota(kde.Current())).FontSize(12.5).TextColor(p.MutedText)
			})
			scelto, _ := appPref(keySchema)
			labels := []string{schemaSistema}
			sel := schemaSistema
			for _, s := range schemi() {
				labels = append(labels, s.nome)
				if s.id == scelto {
					sel = s.nome
				}
			}
			if ui.Select(c, &sel, labels).Label("Schema colori").MinWidth(240).Changed() {
				id := ""
				for _, s := range schemi() {
					if s.nome == sel {
						id = s.id
					}
				}
				u.setSchema(id)
			}
		})
		// i colori dello schema in uso
		ui.Row(c).Gap(6).Padding(10, 0, 0, 34).Children(func() {
			for i, col := range []ui.Color{p.Window, p.View, p.Text, p.Accent, p.Positive, p.Neutral, p.Negative, p.Link} {
				ui.Box(c.Key(i)).Size(22, 22).Radius(11).Background(col).Border(1, p.Text.Alpha(0.25))
			}
		})
	})
}

// schemaNota dice lo schema in uso e chi l'ha scelto.
func schemaNota(s kde.Settings) string {
	if v, ok := appPref(keySchema); ok && v != "" {
		return "Scelto per " + Nome + " (in chiyukiappsrc); \"" + schemaSistema + "\" torna alla scelta comune."
	}
	if s.SchemeFrom == kde.FromPrefs {
		return "Quello scelto per tutte le app Chiyuki: " + s.ColorScheme + "."
	}
	return "Quello di Plasma; gli altri valgono solo per " + Nome + "."
}
