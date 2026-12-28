// Package assets sono le immagini dell'app: l'icona, in SVG (sorgente, e
// per le informazioni) e in PNG (per la finestra).
package assets

import _ "embed"

// Icon è l'icona a 256 px, per Window.SetIcon.
//
//go:embed fatturas-actor-256.png
var Icon []byte

// SVG è l'icona in SVG.
//
//go:embed fatturas-actor.svg
var SVG []byte
