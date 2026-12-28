package icone

import "github.com/egoist/mygo/ui"

// Le icone disegnate qui, nel colore del testo (currentColor): i temi di
// icone non hanno l'euro, e la maschera è il logo dell'app. Uguali su Linux
// e su Windows, senza copie del tema.
var (
	// Euro è il simbolo dell'euro, per il fatturato.
	Euro = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16">` +
		`<g fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round">` +
		`<path d="M12.2 3.7A5 5 0 1 0 12.2 12.3"/><path d="M2.6 6.8H9"/><path d="M2.6 9.2H9"/></g></svg>`))

	// Maschera è la maschera della commedia con due euro per occhi, come
	// nell'icona dell'app: il logo della barra laterale. Gli euro sono buchi
	// (una maschera SVG), così si vede lo sfondo della barra.
	Maschera = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16">` +
		`<defs><mask id="occhi" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="16">` +
		`<rect width="16" height="16" fill="#fff"/>` +
		`<g fill="none" stroke="#000" stroke-width="0.9" stroke-linecap="round">` +
		`<path d="M7.10 3.90A2 2 0 1 0 7.10 7.30"/><path d="M3.30 5.10H6.50"/><path d="M3.30 6.30H6.50"/><path d="M12.00 3.90A2 2 0 1 0 12.00 7.30"/><path d="M8.20 5.10H11.40"/><path d="M8.20 6.30H11.40"/></g></mask></defs>` +
		`<path fill="currentColor" fill-rule="evenodd" mask="url(#occhi)" d="M2.5 2.2C5.8 0.9 10.2 0.9 13.5 2.2C13.9 6.8 13 11.4 8 14.8C3 11.4 2.1 6.8 2.5 2.2Z` +
		`M4.5 8.9Q8 13.4 11.5 8.9Q8 10.4 4.5 8.9Z"/></svg>`))
)
