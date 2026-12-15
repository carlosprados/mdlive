package blocks

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdlive/internal/near"
)

// A scene is a D2 diagram told click by click: packets that travel its
// connections and arrive, stop or bounce back; parts that appear, dim, fail
// or light up; a camera that closes in; a log that grows under it. Each step
// is one click of the presentation, and back undoes it. The page draws the
// steps (scene.js); here every name a step uses is checked against what d2
// drew, so a step never animates a box that is not there.
//
// mdbrand prints the same fence as the diagram alone, as written: the PDF is
// the scene's last state.

// sceneKeys are a step's keys, for "did you mean".
var sceneKeys = []string{"packet", "focus", "dim", "highlight", "show", "hide", "state", "badge", "count", "log", "say", "zoom", "at", "board", "repeat", "speed"}

var nodeStates = []string{"down", "degraded", "off", "ok"}

var outcomes = []string{"ok", "blocked", "rejected"}

// d2Part is a shape or a connection as d2 names it in the SVG, its class
// being the base64 of its id.
type d2Part struct {
	class    string
	src, dst string // a connection's ends, full ids; dst first for "<-"
	both     bool   // "--" or "<->": either way
	edge     bool
}

// d2Board is what one board drew: its parts by id, a connection's id being
// "a -> b" (and "a -> b#2" for the second between the same two).
type d2Board struct {
	name  string
	parts map[string]d2Part
	order []string // ids in the SVG's order
}

var (
	b64ClassRe = regexp.MustCompile(`class="([A-Za-z0-9+/]+=*)"`)
	edgeIDRe   = regexp.MustCompile(`^(?:(.*)\.)?\((.+?) (->|<-|<->|--) (.*?)\)\[(\d+)\]$`)
)

// boardParts reads the ids out of a d2 SVG.
func boardParts(name, svg string) d2Board {
	bd := d2Board{name: name, parts: map[string]d2Part{}}
	for _, m := range b64ClassRe.FindAllStringSubmatch(svg, -1) {
		raw, err := base64.StdEncoding.DecodeString(m[1])
		if err != nil {
			continue
		}
		id := html.UnescapeString(string(raw))
		if id == "" || strings.ContainsAny(id, "\n\"") {
			continue
		}
		var p d2Part
		var key string
		if e := edgeIDRe.FindStringSubmatch(id); e != nil {
			if e[4] == "" {
				continue // a sequence diagram's lifeline
			}
			pre := ""
			if e[1] != "" {
				pre = e[1] + "."
			}
			src, dst := pre+e[2], pre+e[4]
			if e[3] == "<-" {
				src, dst = dst, src
			}
			p = d2Part{class: m[1], src: src, dst: dst, both: e[3] == "--" || e[3] == "<->", edge: true}
			key = src + " -> " + dst
			for n := 2; ; n++ {
				if _, taken := bd.parts[key]; !taken {
					break
				}
				key = fmt.Sprintf("%s -> %s#%d", src, dst, n)
			}
		} else {
			if _, seen := bd.parts[id]; seen {
				continue
			}
			p, key = d2Part{class: m[1]}, id
		}
		if _, seen := bd.parts[key]; seen && !p.edge {
			continue
		}
		bd.parts[key] = p
		bd.order = append(bd.order, key)
	}
	return bd
}

func (bd d2Board) nodes() []string {
	var out []string
	for _, k := range bd.order {
		if !bd.parts[k].edge {
			out = append(out, k)
		}
	}
	return out
}

// node is a shape's class, or an error naming the one meant.
func (bd d2Board) node(id string) (string, error) {
	if p, ok := bd.parts[id]; ok && !p.edge {
		return p.class, nil
	}
	return "", fmt.Errorf("%q is no shape of %s%s", id, bd.title(), didYouMean(id, bd.nodes()))
}

func (bd d2Board) title() string {
	if bd.name == "" {
		return "the diagram"
	}
	return "board " + bd.name
}

func didYouMean(id string, known []string) string {
	if c := near.Closest(id, known); c != "" {
		return fmt.Sprintf(": did you mean %q?", c)
	}
	// "fw" for "red.fw": the last part of a nested id.
	var tails []string
	for _, k := range known {
		if strings.HasSuffix(k, "."+id) {
			tails = append(tails, k)
		}
	}
	if len(tails) == 1 {
		return fmt.Sprintf(": a nested shape is named by its full id, %q", tails[0])
	}
	if len(known) > 0 && len(known) <= 12 {
		return ": its shapes are " + strings.Join(known, ", ")
	}
	return ""
}

// hop is the connection from a to b, travelled backwards when d2 drew it
// from b to a.
func (bd d2Board) hop(a, b string, nth int) (sceneHop, error) {
	// Its own way first: in a sequence, db -> api is a message of its own,
	// not api -> db travelled back.
	var found, back []sceneHop
	for _, k := range bd.order {
		p := bd.parts[k]
		switch {
		case !p.edge:
		case p.src == a && p.dst == b:
			found = append(found, sceneHop{Edge: p.class})
		case p.dst == a && p.src == b:
			back = append(back, sceneHop{Edge: p.class, Back: true})
		}
	}
	found = append(found, back...)
	if nth < 1 {
		nth = 1
	}
	if len(found) >= nth {
		return found[nth-1], nil
	}
	for _, id := range []string{a, b} {
		if _, err := bd.node(id); err != nil {
			return sceneHop{}, err
		}
	}
	if len(found) > 0 {
		return sceneHop{}, fmt.Errorf("%s has %d connection(s) between %q and %q, not %d", bd.title(), len(found), a, b, nth)
	}
	return sceneHop{}, fmt.Errorf("%s has no connection between %q and %q, so nothing can travel it: draw %s -> %s, or send the packet by the shapes it passes (path: [%s, …, %s])", bd.title(), a, b, a, b, a, b)
}

// part is a shape or a connection ("a -> b") by id.
func (bd d2Board) part(id string) (string, error) {
	id = strings.TrimSpace(id)
	if e := strings.Fields(id); len(e) == 3 && (e[1] == "->" || e[1] == "<-" || e[1] == "--" || e[1] == "<->") {
		a, b := e[0], e[2]
		if e[1] == "<-" {
			a, b = b, a
		}
		h, err := bd.hop(a, b, 1)
		return h.Edge, err
	}
	return bd.node(id)
}

// The scene as the page plays it: every name already a class of the SVG.
type sceneHop struct {
	Edge string `json:"e"`
	Back bool   `json:"back,omitempty"`
}

type scenePacket struct {
	Hops    []sceneHop `json:"hops"`
	Nodes   []string   `json:"nodes"` // the shapes it passes, first to last
	Labels  []string   `json:"labels"`
	Outcome string     `json:"outcome,omitempty"`
	Reply   string     `json:"reply,omitempty"`
}

type sceneBadge struct {
	On   string `json:"on"`
	Text string `json:"text"`
}

type sceneCount struct {
	On    string `json:"on"`
	Label string `json:"label"`
	Value *int   `json:"value,omitempty"`
	Add   int    `json:"add,omitempty"`
	Of    int    `json:"of,omitempty"`
	Clear bool   `json:"clear,omitempty"`
}

type sceneStep struct {
	Packets   []scenePacket     `json:"packets,omitempty"`
	Focus     []string          `json:"focus,omitempty"`
	Highlight []string          `json:"highlight,omitempty"`
	Dim       []string          `json:"dim,omitempty"`
	Show      []string          `json:"show,omitempty"`
	Hide      []string          `json:"hide,omitempty"`
	State     map[string]string `json:"state,omitempty"`
	Badges    []sceneBadge      `json:"badges,omitempty"`
	Count     *sceneCount       `json:"count,omitempty"`
	Log       string            `json:"log,omitempty"`
	Say       string            `json:"say,omitempty"`
	Zoom      []string          `json:"zoom,omitempty"` // empty slice: the whole diagram
	ZoomSet   bool              `json:"zoomSet,omitempty"`
	At        string            `json:"at,omitempty"`
	Board     *int              `json:"board,omitempty"`
	Repeat    int               `json:"repeat,omitempty"`
	Speed     float64           `json:"speed,omitempty"`
}

type sceneEdge struct {
	Src string `json:"s"`
	Dst string `json:"d"`
}

type scenePlay struct {
	Boards []string             `json:"boards"`
	Edges  map[string]sceneEdge `json:"edges"` // a connection's class → its ends' classes
	Steps  []sceneStep          `json:"steps"`
	Speed  float64              `json:"speed,omitempty"`
	Hidden []string             `json:"hidden"` // what a later step shows: hidden at first
}

// scene renders a ```scene fence.
func (r *Result) scene(raw []byte, dir string, b block) (string, error) {
	var spec map[string]any
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		return "", fmt.Errorf("%s: not valid YAML: %w", b, err)
	}
	src, err := sceneSource(spec, dir, b, r)
	if err != nil {
		return "", err
	}
	for k := range spec {
		if k != "d2" && k != "diagram" && k != "steps" && k != "speed" {
			return "", fmt.Errorf("%s: unknown key %q%s; a scene has d2: (or diagram: file.d2), steps: and speed:", b, k, didYouMean(k, []string{"d2", "diagram", "steps", "speed"}))
		}
	}
	rawSteps, ok := spec["steps"].([]any)
	if !ok || len(rawSteps) == 0 {
		return "", fmt.Errorf("%s has no steps: give it steps:, a list with one entry per click (packet:, show:, focus:, log: …), or make it a ```d2 diagram", b)
	}
	// Every board a step names, root first, rendered in both themes.
	boardNames := []string{""}
	for _, s := range rawSteps {
		if m, ok := s.(map[string]any); ok {
			if n, ok := m["board"].(string); ok && n != "root" && n != "" && !slices.Contains(boardNames, n) {
				boardNames = append(boardNames, n)
			}
		}
	}
	var svgs [][2]string
	var boards []d2Board
	for _, name := range boardNames {
		t := name
		pair, err := r.d2SVGs(src, dir, b, &t)
		if err != nil {
			if name != "" {
				return "", fmt.Errorf("%s: board %q: %w (a board is a d2 layer, scenario or step: layers: { %s: {…} })", b, name, err, name)
			}
			return "", err
		}
		svgs = append(svgs, pair)
		boards = append(boards, boardParts(name, pair[0]))
	}
	play, err := sceneSteps(rawSteps, boards, b)
	if err != nil {
		return "", err
	}
	play.Boards = boardNames
	if v, ok := spec["speed"]; ok {
		if play.Speed, err = speedOf(v); err != nil {
			return "", fmt.Errorf("%s: %w", b, err)
		}
	}
	return sceneFigure(b, play, boardNames, svgs)
}

// sceneSource is the d2 a scene draws: inline (d2: |) or a file.
func sceneSource(spec map[string]any, dir string, b block, r *Result) ([]byte, error) {
	inline, _ := spec["d2"].(string)
	file, _ := spec["diagram"].(string)
	switch {
	case inline != "" && file != "":
		return nil, fmt.Errorf("%s has both d2: and diagram:; keep one", b)
	case inline != "":
		return []byte(inline), nil
	case file != "":
		p := file
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", b, err)
		}
		r.Refs = append(r.Refs, p)
		return raw, nil
	}
	return nil, fmt.Errorf("%s has no diagram: give it d2: | followed by the diagram, or diagram: file.d2", b)
}

func strList(v any) ([]string, bool) {
	switch x := v.(type) {
	case string:
		return []string{x}, true
	case []any:
		var out []string
		for _, e := range x {
			s, ok := e.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	}
	return nil, false
}

func anyList(v any) []any {
	if l, ok := v.([]any); ok {
		return l
	}
	return []any{v}
}

func intOf(v any) (int, bool) {
	n, ok := v.(int)
	return n, ok
}

// speedOf is a tempo: 0.5 plays at half speed, 2 at double. Out of 0.25-4
// a packet either crawls past the room's patience or is gone unseen.
func speedOf(v any) (float64, error) {
	var f float64
	switch x := v.(type) {
	case int:
		f = float64(x)
	case float64:
		f = x
	case string:
		var err error
		if f, err = strconv.ParseFloat(x, 64); err != nil {
			f = 0
		}
	}
	if f < 0.25 || f > 4 {
		return 0, fmt.Errorf("speed: %v is no tempo: give 0.25 to 4 (0.5 half speed, 2 double)", v)
	}
	return f, nil
}

// sceneSteps turns the steps as written into what the page plays, checking
// every name against the board the step is on.
func sceneSteps(raw []any, boards []d2Board, b block) (scenePlay, error) {
	play := scenePlay{Edges: map[string]sceneEdge{}}
	for _, bd := range boards {
		for _, k := range bd.order {
			p := bd.parts[k]
			if p.edge {
				play.Edges[p.class] = sceneEdge{Src: bd.parts[p.src].class, Dst: bd.parts[p.dst].class}
			}
		}
	}
	shown := map[string]bool{}
	at := 0 // the board the scene is on
	for i, rs := range raw {
		where := fmt.Sprintf("%s, step %d", b, i+1)
		m, ok := rs.(map[string]any)
		if !ok {
			return play, fmt.Errorf("%s is not a map: write each step as keys (packet:, show:, log: …)", where)
		}
		var st sceneStep
		if n, ok := m["board"]; ok {
			name, ok := n.(string)
			if !ok {
				return play, fmt.Errorf("%s: board: is a board's name (a d2 layer, scenario or step), or root", where)
			}
			if name == "root" {
				name = ""
			}
			at = slices.IndexFunc(boards, func(bd d2Board) bool { return bd.name == name })
			st.Board = &at
		}
		bd := boards[at]
		fail := func(err error) (scenePlay, error) { return play, fmt.Errorf("%s: %w", where, err) }
		parts := func(key string) ([]string, error) {
			ids, ok := strList(m[key])
			if !ok {
				return nil, fmt.Errorf("%s: is a name or a list of names", key)
			}
			var out []string
			for _, id := range ids {
				c, err := bd.part(id)
				if err != nil {
					return nil, err
				}
				out = append(out, c)
			}
			return out, nil
		}
		for k, v := range m {
			var err error
			switch k {
			case "packet":
				for _, pv := range anyList(v) {
					var p scenePacket
					p, err = scenePacketOf(pv, bd)
					if err != nil {
						break
					}
					st.Packets = append(st.Packets, p)
				}
			case "focus":
				if s, _ := v.(string); s == "none" || s == "all" {
					st.Focus = []string{}
					break
				}
				st.Focus, err = parts(k)
			case "highlight":
				st.Highlight, err = parts(k)
			case "dim":
				st.Dim, err = parts(k)
			case "show":
				st.Show, err = parts(k)
				for _, c := range st.Show {
					if !shown[c] {
						shown[c] = true
						play.Hidden = append(play.Hidden, c)
					}
				}
			case "hide":
				st.Hide, err = parts(k)
			case "state":
				sm, ok := v.(map[string]any)
				if !ok {
					err = fmt.Errorf("state: is a map, shape: %s", strings.Join(nodeStates, "|"))
					break
				}
				st.State = map[string]string{}
				for id, sv := range sm {
					s, _ := sv.(string)
					if !slices.Contains(nodeStates, s) {
						err = fmt.Errorf("state %q of %q: a shape is %s", s, id, strings.Join(nodeStates, ", "))
						break
					}
					var c string
					if c, err = bd.node(id); err != nil {
						break
					}
					st.State[c] = s
				}
			case "badge":
				for _, bv := range anyList(v) {
					bm, ok := bv.(map[string]any)
					on, _ := bm["on"].(string)
					text := fmt.Sprint(bm["text"])
					if !ok || on == "" || bm["text"] == nil {
						err = fmt.Errorf(`badge: is {on: shape, text: "…"}`)
						break
					}
					var c string
					if c, err = bd.node(on); err != nil {
						break
					}
					st.Badges = append(st.Badges, sceneBadge{On: c, Text: text})
				}
			case "count":
				st.Count, err = sceneCountOf(v, bd)
			case "log", "say":
				s, ok := v.(string)
				if !ok {
					s = fmt.Sprint(v)
				}
				if k == "log" {
					st.Log = s
				} else {
					st.Say = s
				}
			case "zoom":
				st.ZoomSet = true
				if s, _ := v.(string); s == "all" || s == "none" {
					st.Zoom = []string{}
					break
				}
				st.Zoom, err = parts(k)
			case "at":
				s, _ := v.(string)
				st.At, err = bd.node(s)
			case "board":
			case "speed":
				st.Speed, err = speedOf(v)
			case "repeat":
				n, ok := intOf(v)
				if !ok || n < 1 || n > 20 {
					err = fmt.Errorf("repeat: is a number of times, 1 to 20")
				}
				st.Repeat = n
			default:
				err = fmt.Errorf("unknown key %q%s; a step has %s", k, didYouMean(k, sceneKeys), strings.Join(sceneKeys, ", "))
			}
			if err != nil {
				return fail(err)
			}
		}
		if st.Repeat > 0 && len(st.Packets) == 0 {
			return fail(fmt.Errorf("repeat: repeats the step's packets, and it has none"))
		}
		play.Steps = append(play.Steps, st)
	}
	return play, nil
}

// scenePacketOf reads a packet: from/to, or a path of shapes it passes.
func scenePacketOf(v any, bd d2Board) (scenePacket, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return scenePacket{}, fmt.Errorf("packet: is {from: a, to: b} or {path: [a, b, c]}")
	}
	for k := range m {
		known := []string{"from", "to", "path", "label", "labels", "outcome", "reply", "n"}
		if !slices.Contains(known, k) {
			return scenePacket{}, fmt.Errorf("packet: unknown key %q%s; a packet has %s", k, didYouMean(k, known), strings.Join(known, ", "))
		}
	}
	path, _ := strList(m["path"])
	from, _ := m["from"].(string)
	to, _ := m["to"].(string)
	if len(path) == 0 {
		if from == "" || to == "" {
			return scenePacket{}, fmt.Errorf("packet: needs from: and to:, or path: [a, b, …]")
		}
		path = []string{from, to}
	}
	if len(path) < 2 {
		return scenePacket{}, fmt.Errorf("packet: a path passes two shapes at least")
	}
	nth, _ := intOf(m["n"])
	var p scenePacket
	for i := 0; i+1 < len(path); i++ {
		h, err := bd.hop(path[i], path[i+1], nth)
		if err != nil {
			return p, err
		}
		p.Hops = append(p.Hops, h)
	}
	for _, id := range path {
		c, _ := bd.node(id)
		p.Nodes = append(p.Nodes, c)
	}
	if l, ok := strList(m["labels"]); ok {
		if len(l) != len(p.Hops) {
			return p, fmt.Errorf("packet: labels: gives %d label(s) for %d hop(s): one per connection it travels", len(l), len(p.Hops))
		}
		p.Labels = l
	} else if m["label"] != nil {
		for range p.Hops {
			p.Labels = append(p.Labels, fmt.Sprint(m["label"]))
		}
	}
	if o, ok := m["outcome"].(string); ok {
		if !slices.Contains(outcomes, o) {
			return p, fmt.Errorf("packet: outcome %q is %s%s", o, strings.Join(outcomes, ", "), didYouMean(o, outcomes))
		}
		p.Outcome = o
	}
	if m["reply"] != nil {
		if p.Outcome == "blocked" || p.Outcome == "rejected" {
			return p, fmt.Errorf("packet: reply: is the answer that travels back, and a %s packet gets none", p.Outcome)
		}
		// reply: true is an answer with no words of its own.
		if yes, ok := m["reply"].(bool); ok {
			if yes {
				p.Reply = "↩"
			}
		} else {
			p.Reply = fmt.Sprint(m["reply"])
		}
	}
	return p, nil
}

func sceneCountOf(v any, bd d2Board) (*sceneCount, error) {
	m, ok := v.(map[string]any)
	on, _ := m["on"].(string)
	if !ok || on == "" {
		return nil, fmt.Errorf(`count: is {on: shape, label: "…", add: 1, of: 5}`)
	}
	c := &sceneCount{Label: fmt.Sprint(m["label"])}
	if m["label"] == nil {
		c.Label = ""
	}
	var err error
	if c.On, err = bd.node(on); err != nil {
		return nil, err
	}
	if n, ok := intOf(m["value"]); ok {
		c.Value = &n
	}
	c.Add, _ = intOf(m["add"])
	c.Of, _ = intOf(m["of"])
	c.Clear, _ = m["clear"].(bool)
	if c.Value == nil && c.Add == 0 && !c.Clear {
		c.Add = 1
	}
	return c, nil
}

// sceneFigure is the figure: every board in both themes, stacked, the steps
// as JSON beside them.
func sceneFigure(b block, play scenePlay, names []string, svgs [][2]string) (string, error) {
	js, err := json.Marshal(play)
	if err != nil {
		return "", fmt.Errorf("%s: %w", b, err)
	}
	js = []byte(strings.ReplaceAll(string(js), "</", `<\/`))
	var f strings.Builder
	f.WriteString("\n```{=html}\n")
	fmt.Fprintf(&f, "<figure class=\"mdlive-diagram mdlive-scene\" data-mdlive-block=\"scene\" data-mdlive-name=\"%s\" data-mdlive-steps=\"%d\">\n", html.EscapeString(b.String()), len(play.Steps))
	for t, theme := range []string{"mdlive-light", "mdlive-dark"} {
		fmt.Fprintf(&f, "<div class=\"%s mdlive-scene-stage\">", theme)
		for i, name := range names {
			hidden := ""
			if i > 0 {
				hidden = " hidden"
			}
			// Its shape, for a slide to grow it by (scene.js's style).
			ar := ""
			if m := svgSizeRe.FindStringSubmatch(svgs[i][t]); m != nil {
				w, _ := strconv.ParseFloat(m[1], 64)
				h, _ := strconv.ParseFloat(m[2], 64)
				if h > 0 {
					ar = fmt.Sprintf(` style="--mdlive-ar: %.3f"`, w/h)
				}
			}
			fmt.Fprintf(&f, "<div class=\"mdlive-board\" data-board=\"%s\"%s%s>%s</div>", html.EscapeString(name), hidden, ar, svgs[i][t])
		}
		f.WriteString("</div>\n")
	}
	f.WriteString("<div class=\"mdlive-scene-say\" aria-live=\"polite\"></div>\n<div class=\"mdlive-scene-log\" role=\"log\"></div>\n")
	if b.ownCaption() {
		fmt.Fprintf(&f, "<figcaption>%s</figcaption>\n", html.EscapeString(b.caption))
	}
	fmt.Fprintf(&f, "<script type=\"application/json\">%s</script>\n</figure>\n```\n\n", js)
	return f.String(), nil
}
