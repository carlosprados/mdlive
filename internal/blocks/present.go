package blocks

import (
	_ "embed"
	"encoding/json"
)

//go:embed present.js
var presentScript string

// PresentScript shows the page as slides: one per ## section, a cover per #
// section, the title block first. P starts it in the window, F fills the screen, S opens the speaker's
// notes in another window, Esc ends it. deck says the
// source is a talk (style: slides): the browser check then holds every slide
// to the screen.
func PresentScript(lang string, deck bool) string {
	words := map[string]string{
		"present": "Present", "key": "P presents, F full screen, S speaker's notes, ? keys, Esc returns to the page",
		"speaker": "Speaker's notes", "none": "No notes on this slide", "next": "Next", "last": "Last slide",
		"reset": "Reset", "step": "step", "closed": "The slides are closed: P or S on the page",
	}
	if base(lang) == "es" {
		words = map[string]string{
			"present": "Presentar", "key": "P presenta, F pantalla completa, S notas del ponente, ? teclas, Esc vuelve a la página",
			"speaker": "Notas del ponente", "none": "Sin notas en esta diapositiva", "next": "Siguiente", "last": "Última diapositiva",
			"reset": "Reiniciar", "step": "paso", "closed": "La presentación está cerrada: P o S en la página",
		}
	}
	cfg, _ := json.Marshal(map[string]any{"deck": deck, "words": words})
	return `<script type="application/json" id="mdlive-present-config">` + string(cfg) + "</script>\n" + presentScript
}
