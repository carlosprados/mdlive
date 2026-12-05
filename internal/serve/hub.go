package serve

import (
	"context"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Hub serves every Markdown file under a directory from one server: an
// index at /, and each page at /<path>.md/, built the first time it is
// opened and rebuilt on every save from then on. One process and one port
// for a folder of reports, rather than one serve per file.
type Hub struct {
	dir   string
	open  func(src string) (*Server, []string, error)
	title func(src string) string
	logf  func(string, ...any)
	key   string

	ctx  context.Context
	mu   sync.Mutex
	docs map[string]*Server // by path from dir, with slashes
}

// NewHub serves dir; open builds the server of one source, and title reads
// the title its index shows.
func NewHub(dir string, open func(string) (*Server, []string, error), title func(string) string, logf func(string, ...any)) *Hub {
	return &Hub{dir: dir, open: open, title: title, logf: logf, key: dir, docs: map[string]*Server{}}
}

// Start keeps ctx for the watches of the pages built from now on.
func (h *Hub) Start(ctx context.Context) { h.ctx = ctx }

// skipped are directories no report lives in, and that can hold thousands
// of Markdown files of their own.
var skipped = map[string]bool{"node_modules": true, "vendor": true, "_mdlive": true, "site-packages": true}

// maxDocs bounds the index: a folder with more is not a folder of reports.
const maxDocs = 500

// Sources are the Markdown files under the hub's directory, by path from it.
func (h *Hub) Sources() []string {
	var out []string
	_ = filepath.WalkDir(h.dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := e.Name()
		if e.IsDir() {
			if p != h.dir && (strings.HasPrefix(name, ".") || skipped[name]) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(name), ".md") && !strings.HasPrefix(name, ".") {
			rel, _ := filepath.Rel(h.dir, p)
			out = append(out, filepath.ToSlash(rel))
			if len(out) >= maxDocs {
				return fs.SkipAll
			}
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case p == SourcePath:
		if !local(r) {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, h.key)
		return
	case p == "/" || p == "/index.html":
		h.index(w)
		return
	case p == "/favicon.ico":
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// The page is the path up to its first segment that is a .md file (a
	// folder may be called x.md too).
	rel := ""
	for _, seg := range strings.Split(strings.TrimPrefix(p, "/"), "/") {
		rel = strings.TrimPrefix(rel+"/"+seg, "/")
		if strings.EqualFold(filepath.Ext(seg), ".md") {
			if st, err := os.Stat(filepath.Join(h.dir, filepath.FromSlash(filepath.Clean("/"+rel)))); err == nil && st.Mode().IsRegular() {
				break
			}
		}
	}
	if !strings.EqualFold(filepath.Ext(rel), ".md") {
		http.NotFound(w, r)
		return
	}
	if p == "/"+rel {
		// The page's own links are relative: it must sit in a directory.
		http.Redirect(w, r, p+"/", http.StatusMovedPermanently)
		return
	}
	s, err := h.doc(rel)
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "%s<h1>%s does not build</h1><pre>%s</pre><p>Fix it and reload this page.</p>", indexHead(rel), html.EscapeString(rel), html.EscapeString(err.Error()))
		return
	}
	http.StripPrefix("/"+rel, s).ServeHTTP(w, r)
}

// doc is the server of rel, built on first use. A first build that fails is
// not kept: the next request tries again, after the author's fix.
func (h *Hub) doc(rel string) (*Server, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.docs[rel]; s != nil {
		return s, nil
	}
	src := filepath.Join(h.dir, filepath.FromSlash(rel))
	known := false
	for _, x := range h.Sources() {
		known = known || x == rel
	}
	if !known {
		return nil, fmt.Errorf("%s is not a Markdown file under %s", rel, h.dir)
	}
	s, watch, err := h.open(src)
	if err != nil {
		return nil, err
	}
	h.docs[rel] = s
	h.logf("built %s", rel)
	if h.ctx != nil {
		go func() {
			if err := s.Watch(h.ctx, watch); err != nil {
				h.logf("watch %s: %v", rel, err)
			}
		}()
	}
	return s, nil
}

func (h *Hub) index(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	var b strings.Builder
	b.WriteString(indexHead(filepath.Base(h.dir)))
	fmt.Fprintf(&b, "<h1>%s</h1><p class=dir>%s</p><ul>", html.EscapeString(filepath.Base(h.dir)), html.EscapeString(h.dir))
	srcs := h.Sources()
	h.mu.Lock()
	for _, rel := range srcs {
		t := h.title(filepath.Join(h.dir, filepath.FromSlash(rel)))
		if t == "" {
			t = strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
		}
		live := ""
		if h.docs[rel] != nil {
			live = ` <span class=live title="built, rebuilt on save">●</span>`
		}
		fmt.Fprintf(&b, `<li><a href="/%s/">%s</a>%s<span class=path>%s</span></li>`,
			html.EscapeString(rel), html.EscapeString(t), live, html.EscapeString(rel))
	}
	h.mu.Unlock()
	b.WriteString("</ul>")
	if len(srcs) == 0 {
		b.WriteString("<p>No Markdown files here.</p>")
	} else if len(srcs) >= maxDocs {
		fmt.Fprintf(&b, "<p>The first %d files only: serve a narrower folder.</p>", maxDocs)
	}
	b.WriteString("</main></body></html>")
	fmt.Fprint(w, b.String())
}

// indexHead opens the hub's own pages: dark by default, light when the
// system asks for it.
func indexHead(title string) string {
	return `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">` +
		`<title>` + html.EscapeString(title) + ` — mdlive</title><style>` +
		`:root{--bg:#15181b;--fg:#e3e6e8;--muted:#8b949e;--link:#7cb7ff;--line:#2d3034;--live:#3fb950}` +
		`@media (prefers-color-scheme: light){:root{--bg:#fff;--fg:#1f2328;--muted:#59636e;--link:#0a58ca;--line:#d8dee4;--live:#1a7f37}}` +
		`body{margin:0;background:var(--bg);color:var(--fg);font:16px/1.5 system-ui,sans-serif}` +
		`main{max-width:52rem;margin:0 auto;padding:2rem 16px}h1{margin:0 0 .2rem;font-weight:600}` +
		`.dir,.path{color:var(--muted);font-size:.85rem}.dir{margin:0 0 1.5rem;word-break:break-all}` +
		`ul{list-style:none;padding:0;margin:0}li{padding:.6rem 0;border-top:1px solid var(--line);display:flex;flex-wrap:wrap;gap:.2rem .6rem;align-items:baseline}` +
		`a{color:var(--link);text-decoration:none;font-weight:500}a:hover{text-decoration:underline}.path{flex-basis:100%}` +
		`.live{color:var(--live);font-size:.7rem}pre{white-space:pre-wrap;background:#2b0d0d;color:#ffd7d7;padding:1rem;border-radius:8px}` +
		`</style></head><body><main>`
}
