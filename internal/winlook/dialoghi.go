package winlook

import (
	"os"
	"runtime"
)

// Dialoghi fa usare i selettori di file del sistema. Su Linux MyGO apre
// GtkFileChooserNative di GTK 3, che passa dal portale (su Plasma il
// selettore di KDE) solo dentro Flatpak o con GTK_USE_PORTAL=1: la mette,
// se non c'è già (chi la imposta a 0 tiene GTK). Su Windows MyGO usa già
// IFileOpenDialog, il selettore di Esplora file, e non serve niente.
//
// Va chiamata prima del primo dialogo. Quando libchiyuki lo farà da sé
// per tutte le app, questa si toglie.
func Dialoghi() {
	if runtime.GOOS != "linux" {
		return
	}
	if _, ok := os.LookupEnv("GTK_USE_PORTAL"); !ok {
		os.Setenv("GTK_USE_PORTAL", "1")
	}
}
