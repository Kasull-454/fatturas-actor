package ui

import (
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"

	"github.com/Kasull-454/fatturas-actor/internal/icone"
)

// Le voci della trasparenza: quella del sistema (la scelta di
// chiyukiappsrc, o lo stile di Plasma) o niente trasparenza.
const (
	trasparenzaSistema = "Usa la trasparenza di sistema"
	trasparenzaOpaca   = "Opaca"
)

// applyTrasparenza dà all'app la trasparenza scelta: opaca, o quella del
// sistema (l'app non sceglie).
func (u *UI) applyTrasparenza() {
	if t, ok := kde.ParseTransparency(u.Stato.Trasparenza); ok && t == kde.TransparencyOpaque {
		kde.SetTransparency(kde.TransparencyOpaque)
	} else {
		kde.SetTransparency(kde.TransparencyUnset)
	}
	u.invalidate()
}

// setTrasparenza sceglie la trasparenza (opaca o no) e la ricorda.
func (u *UI) setTrasparenza(opaca bool) {
	u.Stato.Trasparenza = ""
	if opaca {
		u.Stato.Trasparenza = kde.TransparencyOpaque.String()
	}
	u.saveStato()
	u.applyTrasparenza()
}

// trasparenzaCard è la scelta della trasparenza, accanto allo schema
// colori: dice quella in uso e se vale solo dal prossimo avvio.
func (u *UI) trasparenzaCard(c *ui.Context, pc *kirigo.PageContext) {
	p := pc.Palette
	cur := kde.Current()
	kirigo.Card(c, pc, func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Wrap().Children(func() {
			if svg := kirigo.Icon(icone.Trasparenza, 22); svg != nil {
				ui.Icon(c, svg).Size(22, 22).TextColor(p.Accent).Shrink(0)
			}
			ui.Column(c).Gap(2).Grow(1).Shrink(1).MinWidth(200).Children(func() {
				ui.Text(c, "Trasparenza").Bold()
				ui.Text(c, trasparenzaNota(cur)).FontSize(12.5).TextColor(p.MutedText)
			})
			sel := trasparenzaSistema
			if u.Stato.Trasparenza == kde.TransparencyOpaque.String() {
				sel = trasparenzaOpaca
			}
			if ui.Select(c, &sel, []string{trasparenzaSistema, trasparenzaOpaca}).Label("Trasparenza").MinWidth(240).Changed() {
				u.setTrasparenza(sel == trasparenzaOpaca)
			}
		})
		if u.App.NeedsRestartForTransparency() {
			ui.Row(c).Padding(8, 0, 0, 34).Children(func() {
				kirigo.InlineMessage(c, pc, kirigo.Information, "La finestra è nata opaca: la trasparenza torna dal prossimo avvio.")
			})
		}
	})
}

// trasparenzaNota dice la trasparenza in uso e chi l'ha scelta.
func trasparenzaNota(s kde.Settings) string {
	switch {
	case s.TransparencyFrom == kde.FromApp:
		return "Opaca per " + Nome + ": niente trasparenza né sfocatura dietro la finestra."
	case s.TransparencyFrom == kde.FromPrefs && s.Transparency == kde.TransparencyOpaque:
		return "Ora opaca: è la scelta per le app Chiyuki in chiyukiappsrc."
	case s.TransparencyFrom == kde.FromPrefs:
		return "Ora quella dello stile: è la scelta per le app Chiyuki in chiyukiappsrc."
	}
	return "Quella dello stile di Plasma (trasparente con Aurora, per esempio); Opaca la toglie solo a " + Nome + "."
}
