package blocks

import (
	_ "embed"
	"encoding/json"
)

//go:embed scene.js
var sceneScript string

// SceneScript steps through the blocks a click steps (scenes, terminals,
// charts with steps=N), with the page's bar in its language.
func SceneScript(lang string) string {
	words := map[string]string{"play": "Play the steps", "pause": "Pause", "first": "First step", "back": "Step back", "next": "Next step", "step": "step"}
	if base(lang) == "es" {
		words = map[string]string{"play": "Reproducir los pasos", "pause": "Pausa", "first": "Primer paso", "back": "Paso anterior", "next": "Paso siguiente", "step": "paso"}
	}
	cfg, _ := json.Marshal(map[string]any{"words": words})
	return `<script type="application/json" id="mdlive-steppers-config">` + string(cfg) + "</script>\n" + sceneScript
}
