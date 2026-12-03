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
// to the screen. duration is the talk's minutes, for the speaker's pace.
func PresentScript(lang string, deck bool, duration float64) string {
	words := map[string]any{
		"present": "Present", "key": "P presents, F full screen, S speaker's notes, ? keys, Esc returns to the page",
		"speaker": "Speaker's notes", "none": "No notes on this slide", "next": "Next", "last": "Last slide",
		"reset": "Reset", "step": "step", "closed": "The slides are closed: P or S on the page",
		"overview": "All slides", "helpTitle": "Keys",
		"target": "target", "behind": "behind", "ahead": "ahead", "onTime": "on time",
		"help": [][2]string{
			{"P", "Present in the window"}, {"F", "Full screen"},
			{"→ Space PgDn", "Next"}, {"← PgUp", "Back"}, {"Home End", "First, last slide"},
			{"12 Enter", "Go to slide 12"}, {"O", "All slides"}, {"S", "Speaker's notes"},
			{"B W", "Black or white screen"}, {"L", "Laser pointer"}, {"D", "Draw on the slide"}, {"C", "Wipe the drawing"}, {"T", "Light or dark"},
			{"?", "These keys"}, {"Esc", "Back to the page"},
		},
	}
	if base(lang) == "es" {
		words = map[string]any{
			"present": "Presentar", "key": "P presenta, F pantalla completa, S notas del ponente, ? teclas, Esc vuelve a la página",
			"speaker": "Notas del ponente", "none": "Sin notas en esta diapositiva", "next": "Siguiente", "last": "Última diapositiva",
			"reset": "Reiniciar", "step": "paso", "closed": "La presentación está cerrada: P o S en la página",
			"overview": "Todas las diapositivas", "helpTitle": "Teclas",
			"target": "objetivo", "behind": "tarde", "ahead": "adelantado", "onTime": "a tiempo",
			"help": [][2]string{
				{"P", "Presentar en la ventana"}, {"F", "Pantalla completa"},
				{"→ Espacio AvPág", "Siguiente"}, {"← RePág", "Anterior"}, {"Inicio Fin", "Primera, última"},
				{"12 Intro", "Ir a la diapositiva 12"}, {"O", "Todas las diapositivas"}, {"S", "Notas del ponente"},
				{"B W", "Pantalla en negro o en blanco"}, {"L", "Puntero láser"}, {"D", "Dibujar en la diapositiva"}, {"C", "Borrar el dibujo"}, {"T", "Tema claro u oscuro"},
				{"?", "Estas teclas"}, {"Esc", "Volver a la página"},
			},
		}
	}
	cfg, _ := json.Marshal(map[string]any{"deck": deck, "duration": duration, "words": words})
	return `<script type="application/json" id="mdlive-present-config">` + string(cfg) + "</script>\n" + presentScript
}
