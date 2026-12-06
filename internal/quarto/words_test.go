package quarto

import (
	"strings"
	"testing"

	"github.com/carlosprados/mdlive/internal/brand"
)

// A slip in a colour's class printed the words black, exit 0; a class far
// from every colour, or one in code, is the author's and passes.
func TestWordClasses(t *testing.T) {
	named := Named(brand.Brand{Named: map[string]string{"pending": "#8A6D00"}})
	for _, c := range []struct{ body, want string }{
		{"Un [Rojo]{.ko} y [x]{.accent} y [p]{.pending}.", ""},
		{"Un [c]{.box} y [n]{.note} y [s]{.smaller}.", ""},
		{"Código `[x]{.kO}`.\n\n```\n::: {.ok}\n```\n", ""},
		{"Un [Rojo]{.kO}.", ".kO — did you mean .ko?"},
		{"Un [v]{.okk}.", "did you mean .ok?"},
		{"Un [p]{.pendng}.", "did you mean .pending?"},
		{"\n\n::: {.accent}\nbloque\n:::\n", "line 3: ::: {.accent} colours a block"},
		{"::: ok\nbloque\n:::\n", "::: {.ok} colours a block"},
	} {
		err := WordClasses(c.body, named, 1)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%q: %v, want %q", c.body, err, c.want)
		}
	}
}
