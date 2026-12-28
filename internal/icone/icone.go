// Package icone sono i nomi delle icone del tema che l'app usa: quelli
// dell'interfaccia e quelli di libchiyuki (pulsanti della finestra, barra
// laterale, messaggi). La copia per Windows (cmd/fatturas-snapshot) prende
// dal tema solo queste.
package icone

const (
	Fatturato    = "office-chart-bar"
	Fatture      = "view-list-details"
	Proforma     = "document-new"
	Carta        = "document-edit"
	Impostazioni = "configure"
	Informazioni = "help-about"
	Aggiorna     = "view-refresh"
	Cartella     = "folder-open"
	PDF          = "application-pdf"
	Esporta      = "document-export"
	Salva        = "document-save"
	Elimina      = "edit-delete"
	Aggiungi     = "list-add"
	Rimuovi      = "list-remove"
	Apri         = "document-open"
	Duplica      = "edit-copy"
	Cerca        = "search"
	Svuota       = "edit-clear"
	Indietro     = "go-previous"
	Chiudi       = "window-close"
	Avviso       = "dialog-warning"
	Cliente      = "user-identity"
	Calendario   = "view-calendar"
	Predefinita  = "starred"
	CartaBianca  = "document-new-from-template"
	Colori       = "preferences-desktop-color"
	Trasparenza  = "preferences-desktop-effects"
	Ricevute     = "document-import"
	Pagata       = "checkmark"
)

// Tutte sono i nomi da copiare, con le varianti -symbolic.
func Tutte() []string {
	ui := []string{Fatturato, Fatture, Proforma, Carta, Impostazioni, Informazioni, Aggiorna, Cartella, PDF, Esporta,
		Salva, Elimina, Aggiungi, Rimuovi, Apri, Duplica, Cerca, Svuota, Indietro, Chiudi, Avviso, Cliente, Calendario,
		Predefinita, CartaBianca, Colori, Trasparenza, Ricevute, Pagata}
	// quelle di libchiyuki (kirigo, controls)
	lib := []string{"application-menu", "open-menu", "overflow-menu", "sidebar-collapse", "sidebar-expand", "go-home",
		"dialog-error", "dialog-information", "dialog-positive", "dialog-warning",
		"window-close", "window-minimize", "window-maximize", "window-restore", "window-keep-above",
		"window-keep-below", "window-pin"}
	var out []string
	for _, n := range append(ui, lib...) {
		out = append(out, n+"-symbolic", n)
	}
	return out
}
