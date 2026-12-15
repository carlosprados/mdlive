package blocks

import (
	"encoding/base64"
	"strings"
	"testing"
)

// svgOf is a d2 SVG reduced to what boardParts reads: one group per id, its
// class the id's base64, with d2's HTML escaping (-&gt;).
func svgOf(ids ...string) string {
	var b strings.Builder
	for _, id := range ids {
		id = strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(id)
		b.WriteString(`<g class="` + base64.StdEncoding.EncodeToString([]byte(id)) + `"></g>`)
	}
	return b.String()
}

func cls(id string) string {
	return base64.StdEncoding.EncodeToString([]byte(strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(id)))
}

func TestBoardParts(t *testing.T) {
	bd := boardParts("", svgOf("seq", "seq.a", "seq.b", "(seq.a -- )[0]", "seq.(a -> b)[0]", "seq.(b -> a)[0]", "seq.(a -> b)[1]", "(c <- d)[0]"))
	if _, ok := bd.parts["seq.a -> seq.b"]; !ok {
		t.Fatalf("nested connection not read: %v", bd.order)
	}
	if _, ok := bd.parts["seq.a -> seq.b#2"]; !ok {
		t.Errorf("second connection between the same two lost: %v", bd.order)
	}
	if p := bd.parts["d -> c"]; !p.edge || p.src != "d" {
		t.Errorf("<- not turned round: %+v", p)
	}
	for _, k := range bd.order {
		if strings.Contains(k, "--") {
			t.Errorf("a lifeline taken for a connection: %q", k)
		}
	}
	// A sequence's answer is its own message, not the question travelled back.
	h, err := bd.hop("seq.b", "seq.a", 1)
	if err != nil || h.Back || h.Edge != cls("seq.(b -> a)[0]") {
		t.Errorf("hop b→a = %+v, %v", h, err)
	}
	if h, _ := bd.hop("seq.a", "seq.b", 2); h.Edge != cls("seq.(a -> b)[1]") {
		t.Errorf("n: 2 took %+v", h)
	}
	if h, _ := bd.hop("c", "d", 1); !h.Back {
		t.Errorf("against the arrow, not travelled back: %+v", h)
	}
}

func TestSceneSteps(t *testing.T) {
	bd := boardParts("", svgOf("cliente", "red", "red.fw", "api", "(cliente -> red.fw)[0]", "(red.fw -> api)[0]"))
	b := block{kind: "scene", n: 1}
	for _, c := range []struct {
		step map[string]any
		want string
	}{
		{map[string]any{"packet": map[string]any{"from": "cliente", "to": "fw"}}, `full id, "red.fw"`},
		{map[string]any{"packet": map[string]any{"from": "clinte", "to": "red.fw"}}, `did you mean "cliente"`},
		{map[string]any{"packet": map[string]any{"from": "cliente", "to": "api"}}, "no connection between"},
		{map[string]any{"focs": []any{"api"}}, `did you mean "focus"`},
		{map[string]any{"packet": map[string]any{"from": "cliente", "to": "red.fw", "outcome": "blokced"}}, `did you mean "blocked"`},
		{map[string]any{"repeat": 3}, "has none"},
		{map[string]any{"state": map[string]any{"api": "caido"}}, "down, degraded"},
	} {
		_, err := sceneSteps([]any{c.step}, []d2Board{bd}, b)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err = %v, want %q", c.step, err, c.want)
		}
	}
	play, err := sceneSteps([]any{
		map[string]any{"packet": map[string]any{"path": []any{"cliente", "red.fw", "api"}, "labels": []any{"7781", "5309"}, "reply": true}},
		map[string]any{"show": []any{"api"}},
	}, []d2Board{bd}, b)
	if err != nil {
		t.Fatal(err)
	}
	p := play.Steps[0].Packets[0]
	if len(p.Hops) != 2 || p.Labels[1] != "5309" || p.Reply == "" {
		t.Errorf("packet = %+v", p)
	}
	if len(play.Hidden) != 1 || play.Hidden[0] != cls("api") {
		t.Errorf("what a later step shows starts hidden: %v", play.Hidden)
	}
}

func TestTerminal(t *testing.T) {
	out, err := terminal([]byte("banner\n$ ls\na\n```b\n$ \nPS> no\n"), map[string]string{}, block{kind: "terminal", n: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `data-mdlive-steps="2"`) {
		t.Errorf("two commands, an empty one included: %s", out)
	}
	if strings.Contains(strings.SplitN(out, "<script", 2)[0][10:], "```b") {
		t.Errorf("a ``` in the output would close the raw block")
	}
	if _, err := terminal([]byte("PS> dir\n"), map[string]string{}, block{kind: "terminal", n: 1}); err == nil {
		t.Errorf("no $ command and no prompt= passed")
	}
}

func TestStepParam(t *testing.T) {
	with := map[string]any{"params": []any{map[string]any{"name": "step", "value": 0}}}
	if err := stepParam(with, block{steps: 2}); err != nil {
		t.Error(err)
	}
	if err := stepParam(map[string]any{}, block{steps: 2}); err == nil {
		t.Error("steps=2 with no param step passed")
	}
	if err := stepParam(with, block{}); err == nil {
		t.Error("a param step with no steps=N passed")
	}
}

// A tempo out of range, or a word, would play a scene the room cannot follow
// or skip it unseen; it stops instead.
func TestSpeed(t *testing.T) {
	for _, c := range []struct {
		in   any
		want float64
	}{{0.5, 0.5}, {2, 2}, {"0.6", 0.6}, {0.25, 0.25}, {4, 4}, {0.1, 0}, {5, 0}, {"lento", 0}, {nil, 0}} {
		got, err := speedOf(c.in)
		if c.want == 0 && err == nil || c.want != 0 && (err != nil || got != c.want) {
			t.Errorf("speedOf(%v) = %v, %v; want %v", c.in, got, err, c.want)
		}
	}
	if _, err := terminal([]byte("$ ls\n"), map[string]string{"speed": "9"}, block{}); err == nil || !strings.Contains(err.Error(), "0.25 to 4") {
		t.Errorf("terminal speed=9: %v", err)
	}
}
