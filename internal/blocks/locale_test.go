package blocks

import "testing"

// A wrong embed path or key gives an English toolbar on a Spanish page,
// with nothing to say so.
func TestPlotlyLocale(t *testing.T) {
	es := plotlyLocale("es-ES")
	if es == nil || es["name"] != "es" {
		t.Fatalf("es: %v", es)
	}
	if got := es["dictionary"].(map[string]string)["Zoom in"]; got != "Ampliar" {
		t.Errorf("es Zoom in = %q", got)
	}
	if got := es["format"].(map[string]any)["months"].([]string)[1]; got != "febrero" {
		t.Errorf("es months[1] = %q", got)
	}
	if pt := plotlyLocale("pt"); pt == nil || len(pt["dictionary"].(map[string]string)) == 0 {
		t.Errorf("pt has no dictionary")
	}
	// No dictionary upstream: month names still, toolbar English.
	if ca := plotlyLocale("ca"); ca == nil || len(ca["dictionary"].(map[string]string)) != 0 || len(ca["format"].(map[string]any)) == 0 {
		t.Errorf("ca: %v", ca)
	}
	if plotlyLocale("en-GB") != nil || plotlyLocale("") != nil {
		t.Errorf("English got a locale")
	}
}
