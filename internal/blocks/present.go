package blocks

import (
	_ "embed"
	"encoding/json"
)

//go:embed present.js
var presentScript string

//go:embed pause.js
var pauseScript string

// Pause is the pause screen's colours (theme.Neon): its ground and the
// palette its scenes draw in.
type Pause struct {
	BG  string   `json:"bg"`
	Pal []string `json:"pal"`
}

// PresentScript shows the page as slides: one per ## section, a cover per #
// section, the title block first. P starts it in the window, F fills the screen, S opens the speaker's
// notes in another window, Esc ends it. deck says the
// source is a talk (style: slides): the browser check then holds every slide
// to the screen. duration is the talk's minutes, for the speaker's pace.
func PresentScript(lang string, deck bool, duration float64, pause Pause) string {
	words := map[string]any{
		"present": "Present", "key": "P presents, F full screen, S speaker's notes, ? keys, Esc returns to the page",
		"speaker": "Speaker's notes", "none": "No notes on this slide", "next": "Next", "last": "Last slide",
		"reset": "Reset", "step": "step", "closed": "The slides are closed: P or S on the page",
		"overview": "All slides", "helpTitle": "Keys", "close": "Back to the page",
		"target": "target", "behind": "behind", "ahead": "ahead", "onTime": "on time",
		"jot": "A note on this slide (A): Enter keeps it, Esc leaves it", "jotOff": "Notes are kept only under mdlive serve",
		"jotted": "Kept", "jotFail": "Not kept: is serve running?",
		"help": [][2]string{
			{"P", "Present in the window"}, {"F", "Full screen"},
			{"→ Space PgDn", "Next"}, {"← PgUp", "Back"}, {"Swipe ← →", "Next, back (touch)"}, {"Turn sideways", "Present a talk (phone, tablet)"}, {"Home End", "First, last slide"},
			{"12 Enter", "Go to slide 12"}, {"O", "All slides"}, {"S", "Speaker's notes"}, {"A", "Jot a note (speaker's window, under serve)"},
			{"B", "Pause on a moving scene"}, {"W", "Black screen"}, {"L", "Laser pointer"}, {"D", "Draw on the slide"}, {"C", "Wipe the drawing"}, {"T", "Light or dark"},
			{"?", "These keys"}, {"Esc", "Back to the page"},
		},
	}
	if base(lang) == "es" {
		words = map[string]any{
			"present": "Presentar", "key": "P presenta, F pantalla completa, S notas del ponente, ? teclas, Esc vuelve a la página",
			"speaker": "Notas del ponente", "none": "Sin notas en esta diapositiva", "next": "Siguiente", "last": "Última diapositiva",
			"reset": "Reiniciar", "step": "paso", "closed": "La presentación está cerrada: P o S en la página",
			"overview": "Todas las diapositivas", "helpTitle": "Teclas", "close": "Volver a la página",
			"target": "objetivo", "behind": "tarde", "ahead": "adelantado", "onTime": "a tiempo",
			"jot": "Una nota en esta diapositiva (A): Intro la guarda, Esc la deja", "jotOff": "Las notas solo se guardan con mdlive serve",
			"jotted": "Guardada", "jotFail": "No guardada: ¿sigue serve en marcha?",
			"help": [][2]string{
				{"P", "Presentar en la ventana"}, {"F", "Pantalla completa"},
				{"→ Espacio AvPág", "Siguiente"}, {"← RePág", "Anterior"}, {"Deslizar ← →", "Siguiente, anterior (táctil)"}, {"Girar en horizontal", "Presentar una charla (móvil, tableta)"}, {"Inicio Fin", "Primera, última"},
				{"12 Intro", "Ir a la diapositiva 12"}, {"O", "Todas las diapositivas"}, {"S", "Notas del ponente"}, {"A", "Apuntar una nota (ventana del ponente, con serve)"},
				{"B", "Pausa con una escena animada"}, {"W", "Pantalla en negro"}, {"L", "Puntero láser"}, {"D", "Dibujar en la diapositiva"}, {"C", "Borrar el dibujo"}, {"T", "Tema claro u oscuro"},
				{"?", "Estas teclas"}, {"Esc", "Volver a la página"},
			},
		}
	}
	cfg, _ := json.Marshal(map[string]any{"deck": deck, "duration": duration, "words": words, "pause": pause})
	return `<script type="application/json" id="mdlive-present-config">` + string(cfg) + "</script>\n" + presentScript + pauseScript
}
