// Command fatturas è Fattura's Actor: le fatture elettroniche già in XML di
// una cartella, il fatturato fino a oggi, i PDF in stile AssoSoftware e i
// proforma sulla carta intestata.
package main

import (
	"log"

	"github.com/egoist/mygo"

	"github.com/Kasull-454/fatturas-actor/internal/settings"
	"github.com/Kasull-454/fatturas-actor/internal/ui"
	"github.com/Kasull-454/fatturas-actor/internal/winlook"
)

func main() {
	winlook.Apply()                  // su Windows: l'aspetto di Plasma copiato da Linux
	winlook.Dialoghi()               // su Linux: il selettore di file del sistema (il portale), non quello di GTK
	mygo.App.SetName(settings.AppID) // l'app_id della finestra: quello del file .desktop
	st := &settings.Store{}
	if err := st.Migra(); err != nil {
		log.Printf("impostazioni del nome di prima non spostate: %v", err)
	}
	app := ui.New(st)
	mygo.App.WhenReady(func() { app.NewWindow() })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
