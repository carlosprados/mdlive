package blocks

import (
	_ "embed"
	"encoding/json"
)

//go:embed present.js
var presentScript string

// PresentScript shows the page as slides: one per ## section, a cover per #
// section, the title block first. P starts it, Esc ends it. deck says the
// source is a talk (style: slides): the browser check then holds every slide
// to the screen.
func PresentScript(lang string, deck bool) string {
	words := map[string]string{"present": "Present", "key": "P presents, Esc returns to the page"}
	if base(lang) == "es" {
		words = map[string]string{"present": "Presentar", "key": "P presenta, Esc vuelve a la página"}
	}
	cfg, _ := json.Marshal(map[string]any{"deck": deck, "words": words})
	return `<script type="application/json" id="mdlive-present-config">` + string(cfg) + "</script>\n" + presentScript
}
