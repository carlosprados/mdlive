package blocks

import (
	"strings"
	"testing"
)

// The brand's shades replace theme 0 by token, so two tokens theme 0 draws
// alike (B1 text, B2 line) take their own shades; a shade that happens to be
// a colour of theme 0 is not replaced a second time; an author's own colour
// on its element stays.
func TestRecolour(t *testing.T) {
	shades := map[string]string{}
	for _, tk := range theme0 {
		shades[tk[0]] = "#1111" + strings.ToUpper(strings.Repeat(tk[0][len(tk[0])-1:], 2))
	}
	shades["B1"] = "#0A0F25" // theme 0's N1: must not become N1's shade
	shades["B2"] = "#222222"
	svg := `<svg><style>.fill-B1{fill:#0D32B2;}.stroke-B2{stroke:#0D32B2;}` +
		`@media screen and (prefers-color-scheme:dark){.fill-B1{fill:#0D32B2;}}` +
		`.md{--color-fg-default:#0A0F25;--color-accent-fg:#0D32B2;}</style>` +
		`<rect fill="#0D32B2" class="fill-B1"/><rect style="fill:#0A0F25"/></svg>`
	got := recolour(svg, shades)
	for _, want := range []string{
		`.fill-B1{fill:#0A0F25;}.stroke-B2{stroke:#222222;}`,
		`{.fill-B1{fill:#0A0F25;}}`,
		`--color-fg-default:` + shades["N1"] + `;--color-accent-fg:#222222;`,
		`<rect style="fill:#0A0F25"/>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}
